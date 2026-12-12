package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTodoStoreRequiresBearerToken(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/api/todos", map[string]any{}).AssertUnauthorized()
	client.WithToken("invalid-token").PostJSON("/api/todos", map[string]any{}).AssertUnauthorized()
}

func TestTodoStoreCreatesTodoForDirectUnitMember(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)

	client.WithToken(token).
		PostJSON("/api/todos", todoRequest(unit.ID)).
		AssertCreated().
		AssertJSONPath("success", true).
		AssertJSONPath("data.title", "Prepare the monthly report").
		AssertJSONPath("data.is_completed", false).
		AssertJSONPath("data.unit_id", unit.ID).
		AssertJSONPath("data.unit.id", unit.ID).
		AssertJSONPath("data.unit.name", unit.Name).
		AssertJSONPath("data.user_id", user.ID).
		AssertJSONMissingPath("data.password")
	client.AssertDatabaseHas("todos", db.Values{
		"title":        "Prepare the monthly report",
		"unit_id":      unit.ID,
		"user_id":      user.ID,
		"is_completed": false,
	})
	client.AssertDatabaseCount("todos", 1)
}

func TestTodoStoreRequiresCalendarAndWriteAbilities(t *testing.T) {
	cases := []struct {
		name      string
		abilities []string
	}{
		{name: "calendar only", abilities: []string{models.APITokenAbilityCalendar}},
		{name: "write only", abilities: []string{models.APITokenAbilityTodosWrite}},
		{name: "no abilities"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user, password := createAPITokenUser(t, client)
			grantCalendarPermission(t, client, &user)
			unit := client.Create(factories.Unit)
			assignUserToUnit(t, client, user.ID, unit.ID)
			token := issueAPIToken(t, client, user, password, tc.abilities...)

			client.WithToken(token).PostJSON("/api/todos", todoRequest(unit.ID)).AssertForbidden()
			client.AssertDatabaseEmpty("todos")
		})
	}
}

func TestTodoStoreRechecksAccountPermissionForExistingTokens(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)

	user.CanAccessCalendar = false
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).PostJSON("/api/todos", todoRequest(unit.ID)).AssertForbidden()
	client.AssertDatabaseEmpty("todos")
}

func TestTodoStoreIgnoresClientAuthorID(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)
	body := todoRequest(unit.ID)
	body["user_id"] = int64(999999)

	client.WithToken(token).
		PostJSON("/api/todos", body).
		AssertCreated().
		AssertJSONPath("data.user_id", user.ID)
	client.AssertDatabaseHas("todos", db.Values{"user_id": user.ID, "unit_id": unit.ID})
}

func TestTodoStoreAllowsSuperadminToUseAnyUnit(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	unit := client.Create(factories.Unit)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)

	client.WithToken(token).
		PostJSON("/api/todos", todoRequest(unit.ID)).
		AssertCreated().
		AssertJSONPath("data.unit.id", unit.ID)
	client.AssertDatabaseHas("todos", db.Values{"unit_id": unit.ID, "user_id": user.ID})
}

func TestTodoStoreHidesInaccessibleAndMissingUnits(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	assigned := client.Create(factories.Unit)
	outsideScope := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, assigned.ID)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)

	body := todoRequest(outsideScope.ID)
	client.WithToken(token).
		PostJSON("/api/todos", body).
		AssertNotFound().
		AssertDontSee(outsideScope.Name)

	body = todoRequest(999999999)
	client.WithToken(token).PostJSON("/api/todos", body).AssertNotFound()
	client.AssertDatabaseEmpty("todos")
}

func TestTodoStoreRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name   string
		change func(map[string]any)
	}{
		{name: "short title", change: func(body map[string]any) { body["title"] = "ab" }},
		{name: "missing start_at", change: func(body map[string]any) { delete(body, "start_at") }},
		{name: "timezone-naive start_at", change: func(body map[string]any) { body["start_at"] = "2026-12-12 09:00:00" }},
		{name: "end before start", change: func(body map[string]any) { body["end_at"] = "2026-12-12T08:00:00+03:30" }},
		{name: "missing unit_id", change: func(body map[string]any) { delete(body, "unit_id") }},
		{name: "nonpositive unit_id", change: func(body map[string]any) { body["unit_id"] = int64(0) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user, password := createAPITokenUser(t, client)
			grantCalendarPermission(t, client, &user)
			unit := client.Create(factories.Unit)
			assignUserToUnit(t, client, user.ID, unit.ID)
			token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)
			body := todoRequest(unit.ID)
			tc.change(body)

			client.WithToken(token).PostJSON("/api/todos", body).AssertUnprocessable()
			client.AssertDatabaseEmpty("todos")
		})
	}
}

func TestTodoStoreReturnsServerErrorWithoutPersistingWhenInsertFails(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)

	_, err := db.Unprepared(client.Context(), `
		CREATE OR REPLACE FUNCTION reject_todo_insert_for_test() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'forced todo insert failure'; END; $$;
		CREATE TRIGGER reject_todo_insert_for_test BEFORE INSERT ON todos
		FOR EACH ROW EXECUTE FUNCTION reject_todo_insert_for_test();
	`)
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).
		PostJSON("/api/todos", todoRequest(unit.ID)).
		AssertInternalServerError()
	client.AssertDatabaseEmpty("todos")
}

func assignUserToUnit(t *testing.T, client *laraveltest.Client, userID, unitID int64) {
	t.Helper()
	if err := db.Table("user_units").Insert(client.Context(), db.Values{
		"user_id": userID,
		"unit_id": unitID,
	}); err != nil {
		t.Fatal(err)
	}
}

func todoRequest(unitID int64) map[string]any {
	return map[string]any{
		"title":    "Prepare the monthly report",
		"start_at": "2026-12-12T09:00:00+03:30",
		"end_at":   "2026-12-12T10:00:00+03:30",
		"unit_id":  unitID,
	}
}
