package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTokenIssuanceDefaultsToNoAbilities(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)

	token := issueAPIToken(t, client, user, password)
	if token == "" {
		t.Fatal("expected token issuance to return an access token")
	}

	stored, err := model.Query[models.APIToken]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Abilities.V) != 0 {
		t.Fatalf("expected no default abilities, got %v", stored.Abilities.V)
	}
}

func TestTokenIssuanceStoresRequestedAbilities(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	abilities := []string{models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite}

	response := client.PostJSON("/api/tokens", map[string]any{
		"national_id": *user.NationalID,
		"password":    password,
		"abilities":   abilities,
	}).AssertCreated().AssertJSONCount("abilities", 2).
		AssertJSONPath("abilities.0", models.APITokenAbilityCalendar).
		AssertJSONPath("abilities.1", models.APITokenAbilityTodosWrite)
	if response.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken == "" {
		t.Fatal("expected token issuance to return an access token")
	}

	stored, err := model.Query[models.APIToken]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Abilities.V) != len(abilities) {
		t.Fatalf("expected abilities %v, got %v", abilities, stored.Abilities.V)
	}
	for i, ability := range abilities {
		if stored.Abilities.V[i] != ability {
			t.Fatalf("expected abilities %v, got %v", abilities, stored.Abilities.V)
		}
	}
}

func TestTokenIssuanceRejectsAbilitiesWithoutAccountPermission(t *testing.T) {
	cases := []struct {
		name      string
		abilities []string
	}{
		{name: "calendar", abilities: []string{models.APITokenAbilityCalendar}},
		{name: "todos write", abilities: []string{models.APITokenAbilityTodosWrite}},
		{name: "both", abilities: []string{models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user, password := createAPITokenUser(t, client)

			client.PostJSON("/api/tokens", map[string]any{
				"national_id": *user.NationalID,
				"password":    password,
				"abilities":   tc.abilities,
			}).AssertForbidden()
			client.AssertDatabaseEmpty("api_tokens")
		})
	}
}

func TestTokenIssuanceRejectsUnsupportedAbility(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)

	client.PostJSON("/api/tokens", map[string]any{
		"national_id": *user.NationalID,
		"password":    password,
		"abilities":   []string{"*"},
	}).AssertUnprocessable()
	client.AssertDatabaseEmpty("api_tokens")
}
