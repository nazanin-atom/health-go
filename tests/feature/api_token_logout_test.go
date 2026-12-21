package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestLogoutSoftRevokesCurrentTokenFamilyOnly(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	firstRaw := issueAPIToken(t, client, user, password)
	first := latestAPIToken(t, client, user.ID)
	otherRaw := issueAPIToken(t, client, user, password)
	other := latestAPIToken(t, client, user.ID)
	if first.FamilyID == other.FamilyID {
		t.Fatal("separate logins must start separate token families")
	}

	client.Travel(testTokenLifetime - time.Hour)
	refresh := client.WithToken(firstRaw).PostJSON("/api/token/refresh", map[string]any{}).AssertOK()
	refreshed := refresh.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	replacement := latestAPIToken(t, client, user.ID)
	if replacement.FamilyID != first.FamilyID {
		t.Fatal("refresh replacement must remain in the original token family")
	}

	client.WithToken(refreshed).Delete("/api/tokens/current").AssertNoContent()

	firstAfter := findAPIToken(t, client, first.ID)
	replacementAfter := findAPIToken(t, client, replacement.ID)
	otherAfter := findAPIToken(t, client, other.ID)
	if firstAfter.RevokedAt == nil || firstAfter.RotatedAt == nil {
		t.Fatal("logout must preserve the rotated token row and its rotation lineage while revoking it")
	}
	if replacementAfter.RevokedAt == nil {
		t.Fatal("logout must soft-revoke the current token")
	}
	if otherAfter.RevokedAt != nil {
		t.Fatal("logout must leave another login family active")
	}
	client.WithToken(refreshed).GetJSON("/api/me").AssertUnauthorized()
	client.WithToken(otherRaw).GetJSON("/api/me").AssertOK()
}

func TestConcurrentRefreshAndLogoutRevokeWholeTokenFamily(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	firstRaw := issueAPIToken(t, client, user, password)
	first := latestAPIToken(t, client, user.ID)
	otherRaw := issueAPIToken(t, client, user, password)
	other := latestAPIToken(t, client, user.ID)
	client.Travel(testTokenLifetime - time.Hour)

	start := make(chan struct{})
	refreshStatuses := make(chan int, 1)
	logoutStatuses := make(chan int, 1)
	go func() {
		<-start
		requestClient := client.WithContext(db.Concurrent).WithToken(firstRaw)
		refreshStatuses <- requestClient.PostJSON("/api/token/refresh", map[string]any{}).Status
	}()
	go func() {
		<-start
		requestClient := client.WithContext(db.Concurrent).WithToken(firstRaw)
		logoutStatuses <- requestClient.Delete("/api/tokens/current").Status
	}()
	close(start)

	refreshStatus := <-refreshStatuses
	logoutStatus := <-logoutStatuses
	if refreshStatus != http.StatusOK && refreshStatus != http.StatusUnauthorized {
		t.Fatalf("concurrent refresh status = %d, want 200 or 401", refreshStatus)
	}
	if logoutStatus != http.StatusNoContent && logoutStatus != http.StatusUnauthorized {
		t.Fatalf("concurrent logout status = %d, want 204 or 401", logoutStatus)
	}

	familyRows, err := model.Query[models.APIToken]().WhereEq("family_id", first.FamilyID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(familyRows) == 0 {
		t.Fatal("logout must retain token-family lineage instead of hard-deleting it")
	}
	for _, token := range familyRows {
		if token.RevokedAt == nil {
			t.Fatalf("token %d survived concurrent logout without soft revocation", token.ID)
		}
	}
	otherAfter := findAPIToken(t, client, other.ID)
	if otherAfter.RevokedAt != nil {
		t.Fatal("logout must not revoke another login family")
	}
	client.WithToken(otherRaw).GetJSON("/api/me").AssertOK()
}
