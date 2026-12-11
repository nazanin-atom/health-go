package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestUnitLookupRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/units").AssertUnauthorized()
}

func TestUnitLookupOnlyReturnsUnitsAssignedToTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	assigned := client.Create(factories.Unit)
	outsideScope := client.Create(factories.Unit)

	if err := db.Table("user_units").Insert(client.Context(), db.Values{
		"user_id": user.ID,
		"unit_id": assigned.ID,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		GetJSON("/api/units").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", assigned.ID).
		AssertJSONMissing(map[string]any{"id": outsideScope.ID})
}
