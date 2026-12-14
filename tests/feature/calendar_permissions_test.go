package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCalendarPermissionAdminAPIRequiresBearerToken(t *testing.T) {
	client := tests.New(t)
	path := "/api/admin/users/1/calendar-permission"

	client.GetJSON(path).AssertUnauthorized()
	client.WithToken("invalid-token").GetJSON(path).AssertUnauthorized()
	client.PutJSON(path, map[string]any{"can_access_calendar": true}).AssertUnauthorized()
}

func TestOnlySuperadminsCanManageCalendarPermissions(t *testing.T) {
	client := tests.New(t)
	actor, password := createAPITokenUser(t, client)
	target := client.Create(factories.User)
	token := issueAPIToken(t, client, actor, password)
	path := "/api/admin/users/" + strconv.FormatInt(target.ID, 10) + "/calendar-permission"

	client.WithToken(token).GetJSON(path).AssertForbidden()
	client.WithToken(token).PutJSON(path, map[string]any{"can_access_calendar": true}).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "can_access_calendar": false})
}

func TestSuperadminCanReadGrantAndRevokeCalendarPermission(t *testing.T) {
	client := tests.New(t)
	admin, adminPassword := createAPITokenUser(t, client)
	admin.IsSuperAdmin = true
	if err := model.Save(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}
	target := client.Create(factories.User)
	targetNationalID := "0013542419"
	target.NationalID = &targetNationalID
	target.Password = admin.Password
	if err := model.Save(client.Context(), &target); err != nil {
		t.Fatal(err)
	}
	targetPassword := adminPassword
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, target.ID, unit.ID)
	adminToken := issueAPIToken(t, client, admin, adminPassword)
	path := "/api/admin/users/" + strconv.FormatInt(target.ID, 10) + "/calendar-permission"

	client.WithToken(adminToken).GetJSON(path).
		AssertOK().
		AssertJSONPath("data.user_id", target.ID).
		AssertJSONPath("data.can_access_calendar", false).
		AssertJSONPath("data.effective_calendar_access", false)

	client.WithToken(adminToken).PutJSON(path, map[string]any{"can_access_calendar": true}).
		AssertOK().
		AssertJSONPath("data.can_access_calendar", true).
		AssertJSONPath("data.effective_calendar_access", true)
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "can_access_calendar": true})

	targetToken := issueAPIToken(t, client, target, targetPassword, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)
	client.WithToken(adminToken).PutJSON(path, map[string]any{"can_access_calendar": false}).
		AssertOK().
		AssertJSONPath("data.can_access_calendar", false).
		AssertJSONPath("data.effective_calendar_access", false)
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "can_access_calendar": false})

	client.WithToken(targetToken).PostJSON("/api/todos", todoRequest(unit.ID)).AssertForbidden()
	client.AssertDatabaseEmpty("todos")
}

func TestSuperadminHasEffectiveCalendarAccessWithoutAnExplicitGrant(t *testing.T) {
	client := tests.New(t)
	admin, password := createAPITokenUser(t, client)
	admin.IsSuperAdmin = true
	if err := model.Save(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}
	token := issueAPIToken(t, client, admin, password)
	path := "/api/admin/users/" + strconv.FormatInt(admin.ID, 10) + "/calendar-permission"

	client.WithToken(token).GetJSON(path).
		AssertOK().
		AssertJSONPath("data.can_access_calendar", false).
		AssertJSONPath("data.effective_calendar_access", true)
}

func TestCalendarPermissionUpdateRequiresABooleanValue(t *testing.T) {
	client := tests.New(t)
	admin, password := createAPITokenUser(t, client)
	admin.IsSuperAdmin = true
	if err := model.Save(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}
	target := client.Create(factories.User)
	token := issueAPIToken(t, client, admin, password)
	path := "/api/admin/users/" + strconv.FormatInt(target.ID, 10) + "/calendar-permission"

	client.WithToken(token).PutJSON(path, map[string]any{}).AssertUnprocessable()
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "can_access_calendar": false})
}
