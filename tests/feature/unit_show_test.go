package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/tests"
)

func TestUnitShowRequiresBearerToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/units/1").AssertUnauthorized()
	client.WithToken("invalid-token").GetJSON("/api/units/1").AssertUnauthorized()
}

func TestUnitShowReturnsOnlyDirectlyAssignedUnits(t *testing.T) {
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
		GetJSON("/api/units/"+strconv.FormatInt(assigned.ID, 10)).
		AssertOK().
		AssertJSONPath("data.id", assigned.ID).
		AssertJSONPath("data.name", assigned.Name)

	client.WithToken(token).
		GetJSON("/api/units/" + strconv.FormatInt(outsideScope.ID, 10)).
		AssertNotFound().
		AssertDontSee(outsideScope.Name)
}

func TestSuperAdminCanShowAnyUnit(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	unit := client.Create(factories.Unit)
	token := issueAPIToken(t, client, user, password)

	client.WithToken(token).
		GetJSON("/api/units/"+strconv.FormatInt(unit.ID, 10)).
		AssertOK().
		AssertJSONPath("data.id", unit.ID).
		AssertJSONPath("data.name", unit.Name)
}

func TestUnitShowReturnsNotFoundForMissingID(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	token := issueAPIToken(t, client, user, password)

	client.WithToken(token).GetJSON("/api/units/999999999").AssertNotFound()
	client.WithToken(token).GetJSON("/api/units/not-an-id").AssertNotFound()
}
