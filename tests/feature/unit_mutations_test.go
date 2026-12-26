package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUnitMutationsRequireBearerToken(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/units", map[string]any{"name": "New"}).AssertUnauthorized()
	client.PutJSON("/api/units/1", map[string]any{"name": "Changed"}).AssertUnauthorized()
	client.DeleteJSON("/api/units/1").AssertUnauthorized()
}

func TestUnitMutationsAreRestrictedToSuperAdmins(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	unit := client.Create(factories.Unit)
	token := issueAPIToken(t, client, user, password)
	api := client.WithToken(token)

	api.PostJSON("/api/units", map[string]any{"name": "Blocked"}).AssertForbidden()
	api.PutJSON("/api/units/"+strconv.FormatInt(unit.ID, 10), map[string]any{"name": "Blocked"}).AssertForbidden()
	api.DeleteJSON("/api/units/" + strconv.FormatInt(unit.ID, 10)).AssertForbidden()

	client.AssertDatabaseMissing("units", db.Values{"name": "Blocked"})
	client.AssertDatabaseHas("units", db.Values{"id": unit.ID, "name": unit.Name})
}

func TestSuperAdminCanCreateAUnitWithAnOptionalParent(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	makeSuperAdmin(t, client, &user)
	parent := client.Create(factories.Unit)
	token := issueAPIToken(t, client, user, password)

	response := client.WithToken(token).PostJSON("/api/units", map[string]any{
		"name":      "New child",
		"parent_id": parent.ID,
	}).AssertCreated().AssertJSONPath("success", true).
		AssertJSONPath("data.name", "New child").
		AssertJSONPath("data.parent_id", parent.ID).
		AssertJSONPath("data.is_active", true)

	id := response.JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data.ID
	client.AssertDatabaseHas("units", db.Values{"id": id, "name": "New child", "parent_id": parent.ID, "is_active": true})
}

func TestUnitCreateValidatesNameAndParent(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	makeSuperAdmin(t, client, &user)
	token := issueAPIToken(t, client, user, password)
	api := client.WithToken(token)

	api.PostJSON("/api/units", map[string]any{}).AssertUnprocessable().AssertInvalid("name")
	api.PostJSON("/api/units", map[string]any{"name": "Invalid parent", "parent_id": 999999}).
		AssertUnprocessable().AssertInvalid("parent_id")
}

func TestUnitUpdateValidatesNameAndParent(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	makeSuperAdmin(t, client, &user)
	unit := client.Create(factories.Unit)
	token := issueAPIToken(t, client, user, password)
	path := "/api/units/" + strconv.FormatInt(unit.ID, 10)

	client.WithToken(token).PutJSON(path, map[string]any{"name": ""}).
		AssertUnprocessable().AssertInvalid("name")
	client.WithToken(token).PutJSON(path, map[string]any{"parent_id": 999999}).
		AssertUnprocessable().AssertInvalid("parent_id")
}

func TestSuperAdminCanPartiallyUpdateAndDetachAUnit(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	makeSuperAdmin(t, client, &user)
	parent := client.Create(factories.Unit)
	unit := createUnit(t, client, "Original", &parent.ID)
	token := issueAPIToken(t, client, user, password)
	path := "/api/units/" + strconv.FormatInt(unit.ID, 10)

	client.WithToken(token).PutJSON(path, map[string]any{"name": "Renamed"}).
		AssertOK().AssertJSONPath("success", true).AssertJSONPath("data.name", "Renamed").
		AssertJSONPath("data.parent_id", parent.ID).AssertJSONPath("data.is_active", true)
	client.WithToken(token).PutJSON(path, map[string]any{"parent_id": nil}).
		AssertOK().AssertJSONPath("data.parent_id", nil)
	client.AssertDatabaseHas("units", db.Values{"id": unit.ID, "name": "Renamed", "parent_id": nil})
}

func TestUnitUpdateRejectsSelfAndDescendantParents(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	makeSuperAdmin(t, client, &user)
	root := createUnit(t, client, "Root", nil)
	child := createUnit(t, client, "Child", &root.ID)
	grandchild := createUnit(t, client, "Grandchild", &child.ID)
	token := issueAPIToken(t, client, user, password)

	client.WithToken(token).PutJSON("/api/units/"+strconv.FormatInt(root.ID, 10), map[string]any{
		"parent_id": root.ID,
	}).AssertStatus(422).AssertJSONPath("message", "Cannot set a descendant or self as parent (would create a cycle).")
	client.WithToken(token).PutJSON("/api/units/"+strconv.FormatInt(root.ID, 10), map[string]any{
		"parent_id": grandchild.ID,
	}).AssertStatus(422).AssertJSONPath("message", "Cannot set a descendant or self as parent (would create a cycle).")
	client.AssertDatabaseHas("units", db.Values{"id": root.ID, "parent_id": nil})
}

func TestUnitDeleteBlocksChildrenAccountsAndTodos(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	makeSuperAdmin(t, client, &user)
	root := client.Create(factories.Unit)
	target := createUnit(t, client, "Blocked", &root.ID)
	child := createUnit(t, client, "Child", &target.ID)
	unitToken := issueAPIToken(t, client, user, password)
	api := client.WithToken(unitToken)
	path := "/api/units/" + strconv.FormatInt(target.ID, 10)

	api.DeleteJSON(path).AssertStatus(422).AssertJSONPath("message", "Cannot delete unit with children.")
	client.AssertDatabaseHas("units", db.Values{"id": child.ID})

	if err := model.Delete(client.Context(), &child); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("user_units").Insert(client.Context(), db.Values{"user_id": user.ID, "unit_id": target.ID}); err != nil {
		t.Fatal(err)
	}
	api.DeleteJSON(path).AssertStatus(422).AssertJSONPath("blockers.accounts", 1)
	client.AssertDatabaseHas("units", db.Values{"id": target.ID})

	if _, err := db.Table("user_units").WhereEq("unit_id", target.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("todos").Insert(client.Context(), db.Values{
		"title":      "Keep attached",
		"start_at":   "2026-12-14T00:00:00Z",
		"unit_id":    target.ID,
		"user_id":    user.ID,
		"created_at": "2026-12-14T00:00:00Z",
		"updated_at": "2026-12-14T00:00:00Z",
	}); err != nil {
		t.Fatal(err)
	}
	api.DeleteJSON(path).AssertStatus(422).AssertJSONPath("blockers.todos", 1)
	client.AssertDatabaseHas("units", db.Values{"id": target.ID})
}

func TestSuperAdminCanDeleteAnEmptyUnit(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	makeSuperAdmin(t, client, &user)
	unit := client.Create(factories.Unit)
	token := issueAPIToken(t, client, user, password)

	client.WithToken(token).DeleteJSON("/api/units/"+strconv.FormatInt(unit.ID, 10)).
		AssertOK().AssertJSONPath("success", true)
	client.AssertDatabaseMissing("units", db.Values{"id": unit.ID})
}

func makeSuperAdmin(t *testing.T, client *laraveltest.Client, user *models.User) {
	t.Helper()
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), user); err != nil {
		t.Fatal(err)
	}
}

func createUnit(t *testing.T, client *laraveltest.Client, name string, parentID *int64) models.Unit {
	t.Helper()
	unit := models.Unit{Name: name, ParentID: parentID}
	if err := model.Create(client.Context(), &unit); err != nil {
		t.Fatal(err)
	}
	return unit
}
