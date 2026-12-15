package reports

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

const (
	defaultDays = 30
	maxDays     = 365
	noUnitLabel = "نامشخص"
)

type Filters struct {
	Days string `json:"days"`
}

type todoStats struct {
	Completed int64
	Pending   int64
	Overdue   int64
}

type groupCount struct {
	Value string
	Count int64
}

type unitCount struct {
	UnitName string
	Count    int64
}

type dayCount struct {
	Day   time.Time
	Count int64
}

type dayPoint struct {
	Day   string `json:"day"`
	Count int64  `json:"count"`
}

func Todos(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadReports()); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	days, response := reportDays(filters.Days)
	if response != nil {
		return response
	}

	user := models.CurrentUser(r)
	now := date.Now(r).UTC()
	stats, err := accessibleTodos(db.Table("todos"), user.ID).
		SelectRaw("COALESCE(SUM(CASE WHEN is_completed THEN 1 ELSE 0 END), 0) as completed, COALESCE(SUM(CASE WHEN NOT is_completed THEN 1 ELSE 0 END), 0) as pending, COALESCE(SUM(CASE WHEN NOT is_completed AND end_at IS NOT NULL AND end_at < ? THEN 1 ELSE 0 END), 0) as overdue", now).
		First[todoStats](r)
	if err != nil {
		return web.Fail(err)
	}

	byDay, err := dailySeries(r, accessibleTodos(db.Table("todos"), user.ID), "start_at", days)
	if err != nil {
		return web.Fail(err)
	}

	unitRows, err := accessibleTodos(db.Table("todos"), user.ID).
		LeftJoin("units", "todos.unit_id", "=", "units.id").
		SelectRaw("COALESCE(units.name, ?) as unit_name, COUNT(todos.id) as count", noUnitLabel).
		GroupBy("unit_name").
		Get[unitCount](r)
	if err != nil {
		return web.Fail(err)
	}
	byUnit := make(map[string]int64, len(unitRows))
	for _, row := range unitRows {
		byUnit[row.UnitName] = row.Count
	}

	return web.JSON(map[string]any{
		"completed": stats.Completed,
		"pending":   stats.Pending,
		"overdue":   stats.Overdue,
		"by_day":    byDay,
		"by_unit":   byUnit,
	})
}

func Tickets(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadReports()); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	days, response := reportDays(filters.Days)
	if response != nil {
		return response
	}

	byStatus, err := groupedCounts(r, "tickets", "status")
	if err != nil {
		return web.Fail(err)
	}
	byPriority, err := groupedCounts(r, "tickets", "priority")
	if err != nil {
		return web.Fail(err)
	}
	byDay, err := dailySeries(r, db.Table("tickets"), "created_at", days)
	if err != nil {
		return web.Fail(err)
	}

	var total int64
	for _, count := range byStatus {
		total += count
	}

	return web.JSON(map[string]any{
		"total":       total,
		"by_status":   byStatus,
		"by_priority": byPriority,
		"by_day":      byDay,
	})
}

func reportDays(value string) (int, *web.Response) {
	if value == "" {
		return defaultDays, nil
	}

	numeric, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(numeric) || math.IsInf(numeric, 0) {
		return defaultDays, nil
	}
	if numeric < 1 || numeric >= maxDays+1 {
		return 0, web.Invalid("days", "The days field must be between 1 and 365.")
	}

	return int(numeric), nil
}

func groupedCounts(ctx context.Context, table, column string) (map[string]int64, error) {
	rows, err := db.Table(table).
		SelectRaw(column + " as value, COUNT(*) as count").
		GroupBy(column).
		Get[groupCount](ctx)
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.Value] = row.Count
	}

	return counts, nil
}

func accessibleTodos(query *db.Query, userID int64) *db.Query {
	return query.WhereGroup(func(q *db.Query) *db.Query {
		return q.WhereNotNull("unit_id").OrWhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("unit_id").WhereEq("user_id", userID)
		})
	})
}

func dailySeries(ctx context.Context, query *db.Query, dateColumn string, days int) ([]dayPoint, error) {
	now := date.Now(ctx).UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	firstDay := today.AddDate(0, 0, -days+1)
	afterToday := today.AddDate(0, 0, 1)

	rows, err := query.
		SelectRaw("date("+dateColumn+") as day, COUNT(*) as count").
		WhereGe(dateColumn, firstDay).
		WhereLt(dateColumn, afterToday).
		GroupBy("day").
		OrderBy("day").
		Get[dayCount](ctx)
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.Day.Format(time.DateOnly)] = row.Count
	}

	series := make([]dayPoint, 0, days)
	for day := firstDay; day.Before(afterToday); day = day.AddDate(0, 0, 1) {
		series = append(series, dayPoint{
			Day:   jalaliDate(day),
			Count: counts[day.Format(time.DateOnly)],
		})
	}

	return series, nil
}

func jalaliDate(gregorian time.Time) string {
	jy, jm, jd := gregorianToJalali(gregorian.Year(), int(gregorian.Month()), gregorian.Day())
	return fmt.Sprintf("%04d/%02d/%02d", jy, jm, jd)
}

func gregorianToJalali(gy, gm, gd int) (int, int, int) {
	monthDays := [...]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	gregorianYear := gy
	gy -= 1600
	gm--
	gd--

	dayNumber := 365*gy + (gy+3)/4 - (gy+99)/100 + (gy+399)/400
	for month := 0; month < gm; month++ {
		dayNumber += monthDays[month]
	}
	if gm > 1 && isGregorianLeapYear(gregorianYear) {
		dayNumber++
	}
	dayNumber += gd

	jalaliDayNumber := dayNumber - 79
	jalaliCycles := jalaliDayNumber / 12053
	jalaliDayNumber %= 12053
	jy := 979 + 33*jalaliCycles + 4*(jalaliDayNumber/1461)
	jalaliDayNumber %= 1461
	if jalaliDayNumber >= 366 {
		jy += (jalaliDayNumber - 1) / 365
		jalaliDayNumber = (jalaliDayNumber - 1) % 365
	}

	var jm, jd int
	if jalaliDayNumber < 186 {
		jm = 1 + jalaliDayNumber/31
		jd = 1 + jalaliDayNumber%31
	} else {
		jm = 7 + (jalaliDayNumber-186)/30
		jd = 1 + (jalaliDayNumber-186)%30
	}

	return jy, jm, jd
}

func isGregorianLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
