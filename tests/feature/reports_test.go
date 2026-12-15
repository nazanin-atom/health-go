package feature_test

import (
	"regexp"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type todoReportResponse struct {
	Completed int64            `json:"completed"`
	Pending   int64            `json:"pending"`
	Overdue   int64            `json:"overdue"`
	ByDay     []reportDayPoint `json:"by_day"`
	ByUnit    map[string]int64 `json:"by_unit"`
}

type ticketReportResponse struct {
	Total      int64            `json:"total"`
	ByStatus   map[string]int64 `json:"by_status"`
	ByPriority map[string]int64 `json:"by_priority"`
	ByDay      []reportDayPoint `json:"by_day"`
}

type reportDayPoint struct {
	Day   string `json:"day"`
	Count int64  `json:"count"`
}

func TestReportsRequireBearerTokenAndSuperadminReportAbility(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/reports/todos").AssertUnauthorized()
	client.GetJSON("/api/reports/tickets").AssertUnauthorized()

	user, password := createAPITokenUser(t, client)
	token := issueAPIToken(t, client, user, password)
	client.WithToken(token).GetJSON("/api/reports/todos").AssertForbidden()
	client.WithToken(token).GetJSON("/api/reports/tickets").AssertForbidden()

	client.PostJSON("/api/tokens", map[string]any{
		"national_id": *user.NationalID,
		"password":    password,
		"abilities":   []string{models.APITokenAbilityReportsRead},
	}).AssertForbidden()

	stored, err := model.Query[models.APIToken]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("api_tokens").WhereEq("id", stored.ID).Update(client.Context(), db.Values{
		"abilities": db.NewJSON([]string{models.APITokenAbilityReportsRead}),
	}); err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).GetJSON("/api/reports/todos").AssertForbidden()
}

func TestReportsUnitsEndpointStaysUnavailableWithoutBoundaryAndTypeSchema(t *testing.T) {
	client := tests.New(t)
	_, token := createReportAdmin(t, client)

	client.WithToken(token).GetJSON("/api/reports/units").AssertNotFound()
}

func TestTodosReportAggregatesAccessibleDataAndZeroFillsJalaliDays(t *testing.T) {
	client := tests.New(t)
	admin, token := createReportAdmin(t, client)
	other := client.Create(factories.User)
	unit := client.Create(factories.Unit)
	now := time.Date(2026, time.December, 16, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)

	adminID, otherID, unitID := admin.ID, other.ID, unit.ID
	completedStart := now.AddDate(0, 0, -2)
	overdueStart := now.AddDate(0, 0, -1)
	todayStart := now
	overdueEnd := now.Add(-time.Hour)
	futureEnd := now.Add(time.Hour)
	createReportTodo(t, client, "Completed", completedStart, &overdueEnd, true, &unitID, &adminID)
	createReportTodo(t, client, "Overdue", overdueStart, &overdueEnd, false, &unitID, &adminID)
	createReportTodo(t, client, "Unitless owned", todayStart, &futureEnd, false, nil, &adminID)
	createReportTodo(t, client, "Unitless foreign", todayStart, &futureEnd, false, nil, &otherID)

	response := client.WithToken(token).GetJSON("/api/reports/todos?days=4").AssertOK()
	got := response.JSON[todoReportResponse]()
	if got.Completed != 1 || got.Pending != 2 || got.Overdue != 1 {
		t.Fatalf("todo totals = completed %d, pending %d, overdue %d; want 1, 2, 1", got.Completed, got.Pending, got.Overdue)
	}
	if got.ByUnit[unit.Name] != 2 || got.ByUnit["نامشخص"] != 1 {
		t.Fatalf("by_unit = %#v; want two unit todos and one creator-owned unitless todo", got.ByUnit)
	}
	if len(got.ByDay) != 4 {
		t.Fatalf("by_day length = %d, want 4", len(got.ByDay))
	}
	wantCounts := []int64{0, 1, 1, 1}
	for i, point := range got.ByDay {
		if point.Count != wantCounts[i] {
			t.Errorf("by_day[%d].count = %d, want %d", i, point.Count, wantCounts[i])
		}
		if !regexp.MustCompile(`^\d{4}/\d{2}/\d{2}$`).MatchString(point.Day) {
			t.Errorf("by_day[%d].day = %q, want Jalali YYYY/MM/DD", i, point.Day)
		}
	}
}

func TestReportDaysValidationAndNonnumericFallback(t *testing.T) {
	client := tests.New(t)
	_, token := createReportAdmin(t, client)

	client.WithToken(token).GetJSON("/api/reports/todos").AssertOK().AssertJSONCount("by_day", 30)
	client.WithToken(token).GetJSON("/api/reports/todos?days=0").AssertUnprocessable().AssertInvalid("days")
	client.WithToken(token).GetJSON("/api/reports/todos?days=366").AssertUnprocessable().AssertInvalid("days")
	client.WithToken(token).GetJSON("/api/reports/todos?days=abc").AssertOK().AssertJSONCount("by_day", 30)
	client.WithToken(token).GetJSON("/api/reports/todos?days=1.9").AssertOK().AssertJSONCount("by_day", 1)
}

func TestTicketsReportAggregatesStatusesPrioritiesAndDailyCounts(t *testing.T) {
	client := tests.New(t)
	admin, token := createReportAdmin(t, client)
	unit := client.Create(factories.Unit)
	now := time.Date(2026, time.December, 16, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)

	older := createTicketRecord(t, client, unit.ID, admin.ID, "Older ticket")
	newer := createTicketRecord(t, client, unit.ID, admin.ID, "Newer ticket")
	if _, err := db.Table("tickets").WhereEq("id", older.ID).Update(client.Context(), db.Values{
		"status":     models.TicketStatusAccepted,
		"priority":   models.TicketPriorityUrgent,
		"created_at": now.AddDate(0, 0, -2),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("tickets").WhereEq("id", newer.ID).Update(client.Context(), db.Values{
		"status":     models.TicketStatusCompleted,
		"priority":   models.TicketPriorityLow,
		"created_at": now,
	}); err != nil {
		t.Fatal(err)
	}

	response := client.WithToken(token).GetJSON("/api/reports/tickets?days=3").AssertOK()
	got := response.JSON[ticketReportResponse]()
	if got.Total != 2 || got.ByStatus[models.TicketStatusAccepted] != 1 || got.ByStatus[models.TicketStatusCompleted] != 1 {
		t.Fatalf("ticket total/statuses = %d/%#v; want 2 with one accepted and one completed", got.Total, got.ByStatus)
	}
	if got.ByPriority[models.TicketPriorityUrgent] != 1 || got.ByPriority[models.TicketPriorityLow] != 1 {
		t.Fatalf("by_priority = %#v; want one urgent and one low", got.ByPriority)
	}
	if len(got.ByDay) != 3 || got.ByDay[0].Count != 1 || got.ByDay[1].Count != 0 || got.ByDay[2].Count != 1 {
		t.Fatalf("by_day = %#v; want oldest-first counts [1, 0, 1]", got.ByDay)
	}
}

func TestTicketsReportReturnsZeroFilledSeriesWhenEmpty(t *testing.T) {
	client := tests.New(t)
	_, token := createReportAdmin(t, client)

	response := client.WithToken(token).GetJSON("/api/reports/tickets?days=2").AssertOK()
	got := response.JSON[ticketReportResponse]()
	if got.Total != 0 || len(got.ByStatus) != 0 || len(got.ByPriority) != 0 {
		t.Fatalf("empty ticket report = %#v; want zero total and empty category maps", got)
	}
	if len(got.ByDay) != 2 || got.ByDay[0].Count != 0 || got.ByDay[1].Count != 0 {
		t.Fatalf("empty by_day = %#v; want two zero-count days", got.ByDay)
	}
}

func createReportAdmin(t *testing.T, client *laraveltest.Client) (models.User, string) {
	t.Helper()
	user, password := createAPITokenUser(t, client)
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	return user, issueAPIToken(t, client, user, password, models.APITokenAbilityReportsRead)
}

func createReportTodo(t *testing.T, client *laraveltest.Client, title string, startAt time.Time, endAt *time.Time, completed bool, unitID, userID *int64) {
	t.Helper()
	todo := models.Todo{
		Title:       title,
		StartAt:     startAt,
		EndAt:       endAt,
		IsCompleted: completed,
		UnitID:      unitID,
		UserID:      userID,
	}
	if err := model.Create(client.Context(), &todo); err != nil {
		t.Fatal(err)
	}
}
