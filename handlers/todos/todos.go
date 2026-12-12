package todos

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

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

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateTodo()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreTodo]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	unitQuery := model.Query[models.Unit]().WhereEq("id", form.UnitID)
	if !user.IsSuperAdmin {
		unitIDs, err := db.Table("user_units").
			WhereEq("user_id", user.ID).
			Pluck[int64](r, "unit_id")
		if err != nil {
			return web.Fail(err)
		}
		unitQuery = unitQuery.WhereIn("id", unitIDs)
	}

	units, err := unitQuery.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(units) == 0 {
		return web.Abort(http.StatusNotFound)
	}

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
		Unit:        &units[0],
	}
	if err := model.Create(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"success": true, "data": todo})
}
