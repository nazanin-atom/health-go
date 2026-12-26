package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPanelSessionBootstrapIssuesNoStorePermissionScopedToken(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	response := client.ActingAs(&admin).PostJSON("/session/api-token", map[string]any{}).
		AssertCreated().AssertHeaderContains("Cache-Control", "no-store")
	token := response.JSON[struct {
		AccessToken string   `json:"access_token"`
		Abilities   []string `json:"abilities"`
	}]()
	if token.AccessToken == "" {
		t.Fatal("expected session bootstrap to return a bearer token")
	}
	client.WithToken(token.AccessToken).GetJSON("/api/admin/users").AssertOK()

	client.DeleteJSON("/api/tokens/current").AssertUnauthorized()
}

func TestPanelBootstrapRequiresWebSessionAndScopesAbilities(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/session/api-token", map[string]any{}).AssertUnauthorized()

	user := client.Create(factories.User)
	response := client.ActingAs(&user).PostJSON("/session/api-token", map[string]any{}).AssertCreated()
	token := response.JSON[struct {
		AccessToken string   `json:"access_token"`
		Abilities   []string `json:"abilities"`
	}]()
	for _, ability := range token.Abilities {
		if ability == models.APITokenAbilityReportsRead || ability == models.APITokenAbilityTicketsWrite {
			t.Fatalf("regular account received privileged ability %q", ability)
		}
	}
	client.WithToken(token.AccessToken).GetJSON("/api/admin/users").AssertForbidden()
}

func TestAdminUserManagementAPIListsAndCreatesWithoutSensitiveFields(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	bootstrap := client.ActingAs(&admin).PostJSON("/session/api-token", map[string]any{}).AssertCreated()
	token := bootstrap.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	api := client.WithToken(token)

	api.PostJSON("/api/admin/users", map[string]any{
		"name": "API Created User", "national_id": validNationalID,
		"mobile": nil, "password": password, "password_confirmation": password,
	}).AssertCreated().AssertJSONPath("data.name", "API Created User").
		AssertJSONMissingPath("data.national_id").AssertJSONMissingPath("data.mobile").
		AssertJSONMissingPath("data.email").AssertJSONMissingPath("data.password").
		AssertJSONMissingPath("data.created_at")

	api.GetJSON("/api/admin/users").AssertOK().AssertJSONFragment(map[string]any{
		"name": "API Created User", "is_super_admin": false,
	}).AssertJSONMissingPath("data.0.password").AssertJSONMissingPath("data.0.email").
		AssertJSONMissingPath("data.0.national_id").AssertJSONMissingPath("data.0.mobile").
		AssertJSONMissingPath("data.0.created_at")
	client.AssertDatabaseCount("users", 2)
}
