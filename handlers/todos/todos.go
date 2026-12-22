package todos

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const defaultPerPage = 15

type StoreTodo struct {
	Title       string     `json:"title"`
	StartAt     time.Time  `json:"start_at"`
	EndAt       *time.Time `json:"end_at"`
	IsCompleted *bool      `json:"is_completed"`
	UnitID      int64      `json:"unit_id"`
}

func (f *StoreTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(3), rule.Max(255)),
		rule.Field(&f.StartAt, rule.Required),
		rule.Field(&f.EndAt, rule.AfterOrEqual(&f.StartAt)),
		rule.Field(&f.UnitID, rule.Required, rule.Min(1)),
	)
}

type TodoFilters struct {
	Date        string `json:"date"`
	Month       string `json:"month"`
	Year        string `json:"year"`
	IsCompleted string `json:"is_completed"`
	PerPage     string `json:"per_page"`
}

type UpdateTodo struct {
	Title       validation.Sometimes[string]     `json:"title"`
	StartAt     validation.Sometimes[time.Time]  `json:"start_at"`
	EndAt       validation.Sometimes[*time.Time] `json:"end_at"`
	IsCompleted validation.Sometimes[bool]       `json:"is_completed"`
}

func (f *UpdateTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(3), rule.Max(255)),
		rule.Field(&f.StartAt, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadTodos()); err != nil {
		return web.Fail(err)
	}

	var filters TodoFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	perPage := defaultPerPage
	if filters.PerPage != "" {
		value, err := strconv.Atoi(filters.PerPage)
		if err != nil || value < 1 || value > 100 {
			return web.Invalid("per_page", "The per_page field must be between 1 and 100.")
		}
		perPage = value
	}

	query, err := scopedTodos(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if filters.Date != "" {
		if _, err := time.Parse("2006-01-02", filters.Date); err != nil {
			return web.Invalid("date", "The date field must be a valid date in YYYY-MM-DD format.")
		}
		query = query.WhereDate("start_at", "=", filters.Date)
	}

	month, response := parseBoundedQueryInt("month", filters.Month, 1, 12)
	if response != nil {
		return response
	}
	year, response := parseBoundedQueryInt("year", filters.Year, 1, 9999)
	if response != nil {
		return response
	}
	if filters.Month != "" && filters.Year != "" {
		query = query.WhereMonth("start_at", "=", month).WhereYear("start_at", "=", year)
	}

	if filters.IsCompleted != "" {
		completed, ok := parseBoolean(filters.IsCompleted)
		if !ok {
			return web.Invalid("is_completed", "The is_completed field must be a boolean.")
		}
		query = query.WhereEq("is_completed", completed)
	}

	page, err := query.With("unit").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"data": page.Items(),
		"meta": map[string]any{
			"current_page": page.CurrentPage(),
			"last_page":    page.LastPage(),
			"per_page":     page.PerPage(),
			"total":        page.Total(),
		},
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateTodo()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreTodo]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	completed := false
	if form.IsCompleted != nil {
		completed = *form.IsCompleted
	}
	userID := user.ID
	todo := models.Todo{
		Title:       form.Title,
		StartAt:     form.StartAt,
		EndAt:       form.EndAt,
		IsCompleted: completed,
		UnitID:      &form.UnitID,
		UserID:      &userID,
	}
	created := false
	err = db.Transaction(r, func(ctx context.Context) error {
		units, err := model.Query[models.Unit]().WhereEq("id", form.UnitID).LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(units) == 0 {
			return nil
		}
		if !user.IsSuperAdmin {
			unitIDs, err := lockedAccessibleUnitIDs(ctx, user)
			if err != nil {
				return err
			}
			if !unitIDInScope(form.UnitID, unitIDs) {
				return nil
			}
		}
		todo.Unit = &units[0]
		if err := model.Create(ctx, &todo); err != nil {
			return err
		}
		created = true
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if !created {
		return web.Abort(http.StatusNotFound)
	}

	return web.Created(map[string]any{"success": true, "data": todo})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadTodos()); err != nil {
		return web.Fail(err)
	}

	todo, _, response := scopedTodo(r, models.CurrentUser(r))
	if response != nil {
		return response
	}

	return web.JSON(map[string]any{"success": true, "data": todo})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTodos()); err != nil {
		return web.Fail(err)
	}

	todo, _, response := scopedTodo(r, models.CurrentUser(r))
	if response != nil {
		return response
	}

	form, err := r.Validate[UpdateTodo]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	found := false
	forbidden := false
	invalidDateRange := false
	err = db.Transaction(r, func(ctx context.Context) error {
		rows, err := model.Query[models.Todo]().WhereEq("id", todo.ID).LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}

		lockedTodo := rows[0]
		unitIDs, err := lockedAccessibleUnitIDs(ctx, user)
		if err != nil {
			return err
		}
		if !todoIsAccessible(lockedTodo, user, unitIDs) {
			forbidden = true
			return nil
		}

		startAt, startPresent := form.StartAt.Get()
		if !startPresent {
			startAt = lockedTodo.StartAt
		}
		endAt, endPresent := form.EndAt.Get()
		if !endPresent {
			endAt = lockedTodo.EndAt
		}
		if (startPresent || endPresent) && endAt != nil && endAt.Before(startAt) {
			invalidDateRange = true
			return nil
		}

		if err := model.Update(ctx, &lockedTodo, db.Values{
			"title":        form.Title,
			"start_at":     form.StartAt,
			"end_at":       form.EndAt,
			"is_completed": form.IsCompleted,
		}); err != nil {
			return err
		}
		found = true
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if forbidden {
		return web.Abort(http.StatusForbidden)
	}
	if invalidDateRange {
		return web.Invalid("end_at", "The end date must be after or equal to the start date.")
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}

	updated, err := model.Query[models.Todo]().With("unit").Find(r, todo.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"success": true, "data": updated})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTodos()); err != nil {
		return web.Fail(err)
	}

	todo, _, response := scopedTodo(r, models.CurrentUser(r))
	if response != nil {
		return response
	}
	user := models.CurrentUser(r)
	found := false
	forbidden := false
	err := db.Transaction(r, func(ctx context.Context) error {
		rows, err := model.Query[models.Todo]().WhereEq("id", todo.ID).LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}

		lockedTodo := rows[0]
		unitIDs, err := lockedAccessibleUnitIDs(ctx, user)
		if err != nil {
			return err
		}
		if !todoIsAccessible(lockedTodo, user, unitIDs) {
			forbidden = true
			return nil
		}
		if err := model.Delete(ctx, &lockedTodo); err != nil {
			return err
		}
		found = true
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if forbidden {
		return web.Abort(http.StatusForbidden)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(map[string]any{"success": true, "message": "Todo deleted successfully"})
}

func ToggleComplete(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTodos()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	todo, _, response := scopedTodo(r, user)
	if response != nil {
		return response
	}

	found := false
	inScope := true
	err := db.Transaction(r, func(ctx context.Context) error {
		rows, err := model.Query[models.Todo]().WhereEq("id", todo.ID).LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}

		lockedTodo := rows[0]
		unitIDs, err := lockedAccessibleUnitIDs(ctx, user)
		if err != nil {
			return err
		}
		if !todoIsAccessible(lockedTodo, user, unitIDs) {
			inScope = false
			return nil
		}
		if err := model.Update(ctx, &lockedTodo, db.Values{"is_completed": !lockedTodo.IsCompleted}); err != nil {
			return err
		}
		found = true
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if !inScope {
		return web.Abort(http.StatusForbidden)
	}
	if !found {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	updated, err := model.Query[models.Todo]().With("unit").Find(r, todo.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "data": updated})
}

func scopedTodo(r *web.Request, user *models.User) (models.Todo, []int64, *web.Response) {
	todo, err := model.Query[models.Todo]().With("unit").FromRoute(r, "todo")
	if err != nil {
		return models.Todo{}, nil, web.Fail(err)
	}

	unitIDs, err := accessibleUnitIDs(r, user)
	if err != nil {
		return models.Todo{}, nil, web.Fail(err)
	}
	if !todoIsAccessible(todo, user, unitIDs) {
		return models.Todo{}, nil, web.Abort(http.StatusForbidden)
	}

	return todo, unitIDs, nil
}

func scopedTodos(r *web.Request, user *models.User) (*model.Builder[models.Todo], error) {
	unitIDs, err := accessibleUnitIDs(r, user)
	if err != nil {
		return nil, err
	}

	return model.Query[models.Todo]().WhereGroup(func(q *model.Builder[models.Todo]) *model.Builder[models.Todo] {
		if user.IsSuperAdmin {
			return q.WhereNotNull("unit_id").OrWhereGroup(func(q *model.Builder[models.Todo]) *model.Builder[models.Todo] {
				return q.WhereNull("unit_id").WhereEq("user_id", user.ID)
			})
		}

		return q.WhereIn("unit_id", unitIDs).OrWhereGroup(func(q *model.Builder[models.Todo]) *model.Builder[models.Todo] {
			return q.WhereNull("unit_id").WhereEq("user_id", user.ID)
		})
	}), nil
}

func accessibleUnitIDs(ctx context.Context, user *models.User) ([]int64, error) {
	if user.IsSuperAdmin {
		return nil, nil
	}

	return db.Table("user_units").WhereEq("user_id", user.ID).Pluck[int64](ctx, "unit_id")
}

// Keep write-time checks aligned with health-go's direct-membership policy;
// legacy descendant and session-selected-unit scopes are deliberately not imported.
func lockedAccessibleUnitIDs(ctx context.Context, user *models.User) ([]int64, error) {
	if user.IsSuperAdmin {
		return nil, nil
	}

	return db.Table("user_units").WhereEq("user_id", user.ID).LockForUpdate().Pluck[int64](ctx, "unit_id")
}

func unitIDInScope(unitID int64, unitIDs []int64) bool {
	for _, accessibleUnitID := range unitIDs {
		if unitID == accessibleUnitID {
			return true
		}
	}
	return false
}

func todoIsAccessible(todo models.Todo, user *models.User, unitIDs []int64) bool {
	if todo.UnitID == nil {
		return todo.UserID != nil && *todo.UserID == user.ID
	}
	if user.IsSuperAdmin {
		return true
	}
	return unitIDInScope(*todo.UnitID, unitIDs)
}

func parseBoundedQueryInt(field, value string, min, max int) (int, *web.Response) {
	if value == "" {
		return 0, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < min || parsed > max {
		return 0, web.Invalid(field, "The "+field+" field is invalid.")
	}
	return parsed, nil
}

func parseBoolean(value string) (bool, bool) {
	switch strings.ToLower(value) {
	case "1", "true", "on", "yes":
		return true, true
	case "0", "false", "off", "no":
		return false, true
	default:
		return false, false
	}
}
