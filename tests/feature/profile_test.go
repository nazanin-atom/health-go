package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/tests"
)

func TestCurrentUserProfileRequiresBearerToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/me").AssertUnauthorized()
	client.WithToken("invalid-token").GetJSON("/api/me").AssertUnauthorized()
}

func TestCurrentUserProfileReturnsOnlySafeAccountFields(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	token := issueAPIToken(t, client, user, password)

	client.WithToken(token).
		GetJSON("/api/me").
		AssertOK().
		AssertJSONCount("data", 4).
		AssertJSONPath("data.id", user.ID).
		AssertJSONPath("data.name", user.Name).
		AssertJSONPath("data.email", *user.Email).
		AssertJSONPath("data.is_super_admin", false).
		AssertJSONMissingPath("data.national_id").
		AssertJSONMissingPath("data.mobile").
		AssertJSONMissingPath("data.password").
		AssertJSONMissingPath("data.remember_token")
}

func TestCurrentUserProfileExposesSuperadminRoleToItsOwner(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	token := issueAPIToken(t, client, user, password)

	client.WithToken(token).
		GetJSON("/api/me").
		AssertOK().
		AssertJSONPath("data.is_super_admin", true)
}
