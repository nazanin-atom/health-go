package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTodoReadEndpointsRequireBearerToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/todos").AssertUnauthorized()
	client.GetJSON("/api/todos/1").AssertUnauthorized()
}

func TestTodoIndexScopesDirectUnitsAndNullUnitRowsToTheirCreator(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	otherUser := client.Create(factories.User)
	grantCalendarPermission(t, client, &user)
	unit := client.Create(factories.Unit)
	outsideUnit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosRead)

	inUnit := createTodoRecord(t, client, "In accessible unit", unit.ID, otherUser.ID, false, testTodoTime(2026, time.December, 12, 9), nil)
	outside := createTodoRecord(t, client, "Outside unit", outsideUnit.ID, user.ID, false, testTodoTime(2026, time.December, 12, 9), nil)
	ownedWithoutUnit := createTodoRecord(t, client, "My unitless todo", nil, user.ID, false, testTodoTime(2026, time.December, 13, 9), nil)
	otherWithoutUnit := createTodoRecord(t, client, "Other unitless todo", nil, otherUser.ID, false, testTodoTime(2026, time.December, 13, 9), nil)

	client.WithToken(token).
		GetJSON("/api/todos?per_page=10").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONFragment(map[string]any{"id": inUnit.ID}).
		AssertJSONFragment(map[string]any{"id": ownedWithoutUnit.ID}).
		AssertJSONMissing(map[string]any{"id": outside.ID}).
		AssertJSONMissing(map[string]any{"id": otherWithoutUnit.ID}).
		AssertJSONPath("meta.current_page", 1).
		AssertJSONPath("meta.per_page", 10).
		AssertJSONPath("meta.total", 2)
}

func TestTodoIndexFiltersAndValidatesQueryParameters(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosRead)

	open := createTodoRecord(t, client, "Open in requested date", unit.ID, user.ID, false, testTodoTime(2026, time.December, 12, 9), nil)
	createTodoRecord(t, client, "Completed in requested date", unit.ID, user.ID, true, testTodoTime(2026, time.December, 12, 10), nil)
	createTodoRecord(t, client, "Open in another date", unit.ID, user.ID, false, testTodoTime(2026, time.December, 13, 9), nil)

	client.WithToken(token).
		GetJSON("/api/todos?date=2026-12-12&is_completed=false&per_page=1").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", open.ID).
		AssertJSONPath("meta.per_page", 1).
		AssertJSONPath("meta.total", 1)

	client.WithToken(token).
		GetJSON("/api/todos?month=12&year=2026&is_completed=true").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.title", "Completed in requested date")

	for _, query := range []string{
		"date=not-a-date",
		"month=13&year=2026",
		"month=abc",
		"year=0",
		"per_page=101",
		"per_page=abc",
		"is_completed=maybe",
	} {
		t.Run(query, func(t *testing.T) {
			client.WithToken(token).GetJSON("/api/todos?" + query).AssertUnprocessable()
		})
	}
}

func TestTodoReadAndWriteTokenAbilitiesAreSeparated(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	todo := createTodoRecord(t, client, "Permission test todo", unit.ID, user.ID, false, testTodoTime(2026, time.December, 12, 9), nil)

	calendarOnly := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar)
	client.WithToken(calendarOnly).GetJSON("/api/todos").AssertForbidden()
	readWithoutCalendar := issueAPIToken(t, client, user, password, models.APITokenAbilityTodosRead)
	client.WithToken(readWithoutCalendar).GetJSON("/api/todos").AssertForbidden()

	readToken := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosRead)
	client.WithToken(readToken).
		GetJSON("/api/todos/"+itoa(todo.ID)).
		AssertOK().
		AssertJSONPath("data.id", todo.ID)
	client.WithToken(readToken).
		PutJSON("/api/todos/"+itoa(todo.ID), map[string]any{"title": "Cannot update"}).
		AssertForbidden()
	writeToken := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)
	client.WithToken(writeToken).GetJSON("/api/todos").AssertOK()

	user.CanAccessCalendar = false
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	client.WithToken(readToken).GetJSON("/api/todos").AssertForbidden()
}

func TestTodoShowReturnsNotFoundForMissingAndForbiddenForOutOfScope(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	assigned := client.Create(factories.Unit)
	outside := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, assigned.ID)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosRead)
	outsideTodo := createTodoRecord(t, client, "Outside scope", outside.ID, user.ID, false, testTodoTime(2026, time.December, 12, 9), nil)

	client.WithToken(token).GetJSON("/api/todos/" + itoa(outsideTodo.ID)).AssertForbidden()
	client.WithToken(token).GetJSON("/api/todos/999999999").AssertNotFound()
}

func TestTodoUpdatePreservesUnsentFieldsAndValidatesEffectiveDateRange(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	todo := createTodoRecord(t, client, "Original title", unit.ID, user.ID, false, testTodoTime(2026, time.December, 12, 9), ptrTime(testTodoTime(2026, time.December, 12, 10)))
	legacyInverted := createTodoRecord(t, client, "Legacy inverted range", unit.ID, user.ID, false, testTodoTime(2026, time.December, 12, 10), ptrTime(testTodoTime(2026, time.December, 12, 9)))
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)

	client.WithToken(token).
		PutJSON("/api/todos/"+itoa(todo.ID), map[string]any{
			"end_at": "2026-12-12T08:00:00Z",
		}).
		AssertUnprocessable()
	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "title": "Original title", "is_completed": false})
	client.WithToken(token).
		PutJSON("/api/todos/"+itoa(legacyInverted.ID), map[string]any{"title": "Legacy range remains editable"}).
		AssertOK().
		AssertJSONPath("data.title", "Legacy range remains editable")

	client.WithToken(token).
		PutJSON("/api/todos/"+itoa(todo.ID), map[string]any{
			"title":        "Updated title",
			"is_completed": true,
		}).
		AssertOK().
		AssertJSONPath("success", true).
		AssertJSONPath("data.title", "Updated title").
		AssertJSONPath("data.is_completed", true).
		AssertJSONPath("data.start_at", "2026-12-12T09:00:00Z")
	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "title": "Updated title", "is_completed": true})
}

func TestTodoWriteEndpointsRequireDirectUnitScope(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	assigned := client.Create(factories.Unit)
	outside := client.Create(factories.Unit)
	otherUser := client.Create(factories.User)
	assignUserToUnit(t, client, user.ID, assigned.ID)
	todo := createTodoRecord(t, client, "Outside scope", outside.ID, user.ID, false, testTodoTime(2026, time.December, 12, 9), nil)
	ownedUnitless := createTodoRecord(t, client, "My unitless row", nil, user.ID, false, testTodoTime(2026, time.December, 12, 9), nil)
	otherUnitless := createTodoRecord(t, client, "Other unitless row", nil, otherUser.ID, false, testTodoTime(2026, time.December, 12, 9), nil)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)
	path := "/api/todos/" + itoa(todo.ID)

	client.WithToken(token).PutJSON(path, map[string]any{"title": "No access"}).AssertForbidden()
	client.WithToken(token).Delete(path).AssertForbidden()
	client.WithToken(token).PostJSON(path+"/toggle-complete", map[string]any{}).AssertForbidden()
	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "title": "Outside scope", "is_completed": false})
	client.WithToken(token).
		PutJSON("/api/todos/"+itoa(ownedUnitless.ID), map[string]any{"title": "My updated unitless row"}).
		AssertOK()
	client.WithToken(token).
		PutJSON("/api/todos/"+itoa(otherUnitless.ID), map[string]any{"title": "No access"}).
		AssertForbidden()
}

func TestTodoDeleteRemovesAccessibleRow(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	todo := createTodoRecord(t, client, "Delete me", unit.ID, user.ID, false, testTodoTime(2026, time.December, 12, 9), nil)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)

	client.WithToken(token).
		Delete("/api/todos/"+itoa(todo.ID)).
		AssertOK().
		AssertJSONPath("success", true).
		AssertJSONPath("message", "Todo deleted successfully")
	client.AssertDatabaseMissing("todos", db.Values{"id": todo.ID})
}

func TestTodoToggleCompleteChangesLockedRowEachTime(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantCalendarPermission(t, client, &user)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	todo := createTodoRecord(t, client, "Toggle me", unit.ID, user.ID, false, testTodoTime(2026, time.December, 12, 9), nil)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosWrite)
	path := "/api/todos/" + itoa(todo.ID) + "/toggle-complete"

	client.WithToken(token).
		PostJSON(path, map[string]any{}).
		AssertOK().
		AssertJSONPath("success", true).
		AssertJSONPath("data.is_completed", true)
	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "is_completed": true})

	client.WithToken(token).
		PostJSON(path, map[string]any{}).
		AssertOK().
		AssertJSONPath("data.is_completed", false)
	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "is_completed": false})
}

func TestSuperadminCanReadTodoAcrossUnits(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	unit := client.Create(factories.Unit)
	todo := createTodoRecord(t, client, "Admin-readable todo", unit.ID, user.ID, false, testTodoTime(2026, time.December, 12, 9), nil)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityCalendar, models.APITokenAbilityTodosRead)

	client.WithToken(token).
		GetJSON("/api/todos/"+itoa(todo.ID)).
		AssertOK().
		AssertJSONPath("data.id", todo.ID)
}

func createTodoRecord(t *testing.T, client *laraveltest.Client, title string, unitID any, userID int64, completed bool, start time.Time, end *time.Time) models.Todo {
	t.Helper()
	var unitIDPtr *int64
	switch value := unitID.(type) {
	case int64:
		unitIDPtr = &value
	case *int64:
		unitIDPtr = value
	case nil:
	default:
		t.Fatalf("unexpected unit ID type %T", unitID)
	}
	todo := models.Todo{
		Title:       title,
		StartAt:     start,
		EndAt:       end,
		IsCompleted: completed,
		UnitID:      unitIDPtr,
		UserID:      &userID,
	}
	if err := model.Create(client.Context(), &todo); err != nil {
		t.Fatal(err)
	}
	return todo
}

func testTodoTime(year int, month time.Month, day, hour int) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, time.UTC)
}

func ptrTime(value time.Time) *time.Time {
	return &value
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}
