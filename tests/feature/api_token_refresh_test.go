package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

const testTokenLifetime = 30 * 24 * time.Hour

func TestTokenRefreshRequiresBearerAndFinalHour(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/api/token/refresh", map[string]any{}).AssertUnauthorized()

	user, password := createAPITokenUser(t, client)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityNotificationsRead)
	client.WithToken(token).PostJSON("/api/token/refresh", map[string]any{}).AssertStatus(400)

	client.Travel(testTokenLifetime - time.Hour - time.Second)
	client.WithToken(token).PostJSON("/api/token/refresh", map[string]any{}).AssertStatus(400)
}

func TestTokenRefreshRotatesAndPreservesTheLifetimePolicy(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	oldRaw := issueAPIToken(t, client, user, password, models.APITokenAbilityNotificationsRead)
	old := latestAPIToken(t, client, user.ID)
	oldExpiry := old.ExpiresAt
	client.Travel(testTokenLifetime - time.Hour)

	response := client.WithToken(oldRaw).PostJSON("/api/token/refresh", map[string]any{
		"abilities": []string{models.APITokenAbilityReportsRead},
	}).AssertOK()
	refreshed := response.JSON[struct {
		AccessToken string    `json:"access_token"`
		TokenType   string    `json:"token_type"`
		Abilities   []string  `json:"abilities"`
		ExpiresAt   time.Time `json:"expires_at"`
		ExpiresIn   int64     `json:"expires_in"`
	}]()
	if refreshed.AccessToken == "" || refreshed.AccessToken == oldRaw {
		t.Fatal("expected refresh to return a new bearer token")
	}
	if refreshed.TokenType != "Bearer" {
		t.Fatalf("token_type = %q, want Bearer", refreshed.TokenType)
	}
	if len(refreshed.Abilities) != 1 || refreshed.Abilities[0] != models.APITokenAbilityNotificationsRead {
		t.Fatalf("refresh abilities = %v; refresh must preserve only the old token's allowed grant", refreshed.Abilities)
	}
	if refreshed.ExpiresIn != int64(testTokenLifetime.Seconds()) {
		t.Fatalf("expires_in = %d, want %d", refreshed.ExpiresIn, int64(testTokenLifetime.Seconds()))
	}
	if !refreshed.ExpiresAt.After(oldExpiry) {
		t.Fatalf("new expiry %s should follow old expiry %s under the existing 30-day lifetime policy", refreshed.ExpiresAt, oldExpiry)
	}

	oldAfter := findAPIToken(t, client, old.ID)
	newToken := latestAPIToken(t, client, user.ID)
	if oldAfter.RotatedAt == nil || oldAfter.RevokedAt == nil {
		t.Fatal("expected the old token to be marked rotated and revoked")
	}
	if !oldAfter.ExpiresAt.Equal(oldExpiry) {
		t.Fatalf("old token expiry changed from %s to %s", oldExpiry, oldAfter.ExpiresAt)
	}
	if oldAfter.FamilyID == "" || oldAfter.FamilyID != newToken.FamilyID {
		t.Fatal("expected the replacement token to inherit the old token family")
	}
	if newToken.ID == oldAfter.ID || !newToken.ExpiresAt.Equal(refreshed.ExpiresAt) {
		t.Fatalf("unexpected replacement token record: %#v", newToken)
	}
	client.WithToken(refreshed.AccessToken).GetJSON("/api/me").AssertOK()
}

func TestConcurrentRefreshAllowsOnlyOneRotation(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	rawToken := issueAPIToken(t, client, user, password)
	oldToken := latestAPIToken(t, client, user.ID)
	client.Travel(testTokenLifetime - time.Hour)

	start := make(chan struct{})
	statuses := make(chan int, 2)
	for range 2 {
		go func() {
			<-start
			requestClient := client.WithContext(db.Concurrent).WithToken(rawToken)
			response := requestClient.PostJSON("/api/token/refresh", map[string]any{})
			statuses <- response.Status
		}()
	}
	close(start)

	var successes, unauthorized int
	for range 2 {
		switch status := <-statuses; status {
		case http.StatusOK:
			successes++
		case http.StatusUnauthorized:
			unauthorized++
		default:
			t.Fatalf("concurrent refresh status = %d, want one 200 and one 401", status)
		}
	}
	if successes != 1 || unauthorized != 1 {
		t.Fatalf("concurrent refresh results = %d successful, %d unauthorized; want one of each", successes, unauthorized)
	}

	tokens, err := model.Query[models.APIToken]().WhereEq("user_id", user.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 2 {
		t.Fatalf("concurrent refresh created %d token rows, want original and one replacement", len(tokens))
	}
	oldAfter := findAPIToken(t, client, oldToken.ID)
	newToken := latestAPIToken(t, client, user.ID)
	if oldAfter.RotatedAt == nil || oldAfter.RevokedAt == nil || newToken.ID == oldAfter.ID || newToken.FamilyID != oldAfter.FamilyID {
		t.Fatal("concurrent refresh did not leave exactly one replacement in the original family")
	}
}

func TestReplayingRotatedTokenRevokesOnlyItsFamily(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	oldRaw := issueAPIToken(t, client, user, password)
	old := latestAPIToken(t, client, user.ID)
	otherFamilyRaw := issueAPIToken(t, client, user, password)
	otherFamily := latestAPIToken(t, client, user.ID)
	if old.FamilyID == otherFamily.FamilyID {
		t.Fatal("separate logins must start separate token families")
	}

	client.Travel(testTokenLifetime - time.Hour)
	refresh := client.WithToken(oldRaw).PostJSON("/api/token/refresh", map[string]any{}).AssertOK()
	refreshed := refresh.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	newToken := latestAPIToken(t, client, user.ID)

	client.WithToken(oldRaw).GetJSON("/api/me").AssertUnauthorized()
	client.WithToken(refreshed).GetJSON("/api/me").AssertUnauthorized()
	client.WithToken(otherFamilyRaw).GetJSON("/api/me").AssertOK()

	newAfter := findAPIToken(t, client, newToken.ID)
	otherAfter := findAPIToken(t, client, otherFamily.ID)
	if newAfter.RevokedAt == nil {
		t.Fatal("replaying a rotated token should revoke the active replacement in its family")
	}
	if otherAfter.RevokedAt != nil {
		t.Fatal("replaying one family must not revoke another login family")
	}
}

func TestRefreshDropsAbilitiesNoLongerGrantableToAccount(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	oldRaw := issueAPIToken(t, client, user, password, models.APITokenAbilityReportsRead)
	user.IsSuperAdmin = false
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.Travel(testTokenLifetime - time.Hour)
	response := client.WithToken(oldRaw).PostJSON("/api/token/refresh", map[string]any{}).AssertOK()
	refreshed := response.JSON[struct {
		AccessToken string   `json:"access_token"`
		Abilities   []string `json:"abilities"`
	}]()
	if len(refreshed.Abilities) != 0 {
		t.Fatalf("refresh retained grants after the account lost eligibility: %v", refreshed.Abilities)
	}
	newToken := latestAPIToken(t, client, user.ID)
	if len(newToken.Abilities.V) != 0 {
		t.Fatalf("persisted abilities = %v, want none", newToken.Abilities.V)
	}
	client.WithToken(refreshed.AccessToken).GetJSON("/api/me").AssertOK()
}

func TestExpiredRotatedTokenReplayDoesNotRevokeFamily(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	oldRaw := issueAPIToken(t, client, user, password)
	client.Travel(testTokenLifetime - time.Hour)
	response := client.WithToken(oldRaw).PostJSON("/api/token/refresh", map[string]any{}).AssertOK()
	refreshed := response.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	newToken := latestAPIToken(t, client, user.ID)

	client.Travel(testTokenLifetime + time.Second)
	client.WithToken(oldRaw).GetJSON("/api/me").AssertUnauthorized()
	client.WithToken(refreshed).GetJSON("/api/me").AssertUnauthorized()
	newAfter := findAPIToken(t, client, newToken.ID)
	if newAfter.RevokedAt != nil {
		t.Fatal("an expired rotated token replay must not revoke its family")
	}
}

func latestAPIToken(t *testing.T, client *laraveltest.Client, userID int64) models.APIToken {
	t.Helper()
	token, err := model.Query[models.APIToken]().WhereEq("user_id", userID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func findAPIToken(t *testing.T, client *laraveltest.Client, id int64) models.APIToken {
	t.Helper()
	token, err := model.Query[models.APIToken]().WhereEq("id", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return token
}
