package feature_test

import (
	"testing"

	"app/tests"
)

const privateNoStoreCacheControl = "private, no-store, max-age=0"

func TestAPIResponsesAreNotStoredByCaches(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").
		AssertOK().
		AssertHeader("Cache-Control", privateNoStoreCacheControl)

	client.GetJSON("/api/me").
		AssertUnauthorized().
		AssertHeader("Cache-Control", privateNoStoreCacheControl)

	user, password := createAPITokenUser(t, client)
	issued := client.PostJSON("/api/tokens", map[string]any{
		"national_id": *user.NationalID,
		"password":    password,
	}).AssertCreated().AssertHeader("Cache-Control", privateNoStoreCacheControl)
	token := issued.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	if token == "" {
		t.Fatal("expected token issuance to return an access token")
	}

	client.WithToken(token).GetJSON("/api/me").
		AssertOK().
		AssertHeader("Cache-Control", privateNoStoreCacheControl)
}
