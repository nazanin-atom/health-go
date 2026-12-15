package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUnitLookupRequiresBearerToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/units").AssertUnauthorized()
	client.WithToken("invalid-token").GetJSON("/api/units").AssertUnauthorized()
}

func TestTokenIssuanceRejectsInvalidNationalID(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/tokens", map[string]any{
		"national_id": "not-a-national-id",
		"password":    "pilot-test-password",
	}).AssertStatus(422)
}

func TestTokenIssuanceRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)
	user, _ := createAPITokenUser(t, client)

	client.PostJSON("/api/tokens", map[string]any{
		"national_id": *user.NationalID,
		"password":    "wrong-password",
	}).AssertUnauthorized()
}

func TestUnitLookupOnlyReturnsUnitsAssignedToTheUser(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	assigned := client.Create(factories.Unit)
	outsideScope := client.Create(factories.Unit)

	if err := db.Table("user_units").Insert(client.Context(), db.Values{
		"user_id": user.ID,
		"unit_id": assigned.ID,
	}); err != nil {
		t.Fatal(err)
	}

	token := issueAPIToken(t, client, user, password)
	client.WithToken(token).
		GetJSON("/api/units").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", assigned.ID).
		AssertJSONMissing(map[string]any{"id": outsideScope.ID})
}

func TestSuperAdminTokenCanListAllUnits(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	first := client.Create(factories.Unit)
	second := client.Create(factories.Unit)
	token := issueAPIToken(t, client, user, password)

	client.WithToken(token).
		GetJSON("/api/units").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONFragment(map[string]any{"id": first.ID}).
		AssertJSONFragment(map[string]any{"id": second.ID})
}

func TestExpiredBearerTokenIsRejected(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	token := issueAPIToken(t, client, user, password)

	client.Travel(31 * 24 * time.Hour)
	client.WithToken(token).GetJSON("/api/units").AssertUnauthorized()
}

func TestBearerTokenCanRevokeItself(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	token := issueAPIToken(t, client, user, password)

	client.WithToken(token).Delete("/api/tokens/current").AssertNoContent()
	client.WithToken(token).GetJSON("/api/units").AssertUnauthorized()
}

func createAPITokenUser(t *testing.T, client *laraveltest.Client) (models.User, string) {
	t.Helper()
	return createAPITokenUserWithNationalID(t, client, "1234567891")
}

func createAPITokenUserWithNationalID(t *testing.T, client *laraveltest.Client, nationalID string) (models.User, string) {
	t.Helper()
	user := client.Create(factories.User)
	password := "pilot-test-password"
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	user.NationalID = &nationalID
	user.Password = hashed
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	return user, password
}

func grantCalendarPermission(t *testing.T, client *laraveltest.Client, user *models.User) {
	t.Helper()
	user.CanAccessCalendar = true
	if err := model.Save(client.Context(), user); err != nil {
		t.Fatal(err)
	}
}

func issueAPIToken(t *testing.T, client *laraveltest.Client, user models.User, password string, abilities ...string) string {
	t.Helper()

	credentials := map[string]any{
		"national_id": *user.NationalID,
		"password":    password,
	}
	if len(abilities) > 0 {
		credentials["abilities"] = abilities
	}

	response := client.PostJSON("/api/tokens", credentials).AssertCreated().AssertJSONPath("token_type", "Bearer")
	token := response.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	if token == "" {
		t.Fatal("expected the token issuance response to contain an access token")
	}

	stored, err := model.Query[models.APIToken]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.TokenHash == token || len(stored.TokenHash) != 64 {
		t.Fatal("expected the database to store only the token hash")
	}

	return token
}
