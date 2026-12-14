package calendarpermissions

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateCalendarPermission struct {
	CanAccessCalendar *bool `json:"can_access_calendar"`
}

func (f *UpdateCalendarPermission) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.ManageUsers())
}

func (f *UpdateCalendarPermission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CanAccessCalendar, rule.Required),
	)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": permissionResponse(user)})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateCalendarPermission]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &user, db.Values{"can_access_calendar": *form.CanAccessCalendar}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": permissionResponse(user)})
}

type calendarPermission struct {
	UserID                  int64 `json:"user_id"`
	CanAccessCalendar       bool  `json:"can_access_calendar"`
	EffectiveCalendarAccess bool  `json:"effective_calendar_access"`
}

func permissionResponse(user models.User) calendarPermission {
	return calendarPermission{
		UserID:                  user.ID,
		CanAccessCalendar:       user.CanAccessCalendar,
		EffectiveCalendarAccess: user.HasCalendarPermission(),
	}
}
