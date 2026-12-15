package zabbixpermissions

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateZabbixPermission struct {
	CanAccessZabbix *bool `json:"can_access_zabbix"`
}

func (f *UpdateZabbixPermission) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.ManageUsers())
}

func (f *UpdateZabbixPermission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CanAccessZabbix, rule.Required),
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
	form, err := r.Validate[UpdateZabbixPermission]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &user, db.Values{"can_access_zabbix": *form.CanAccessZabbix}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": permissionResponse(user)})
}

type permission struct {
	UserID                int64 `json:"user_id"`
	CanAccessZabbix       bool  `json:"can_access_zabbix"`
	EffectiveZabbixAccess bool  `json:"effective_zabbix_access"`
}

func permissionResponse(user models.User) permission {
	return permission{
		UserID:                user.ID,
		CanAccessZabbix:       user.CanAccessZabbix,
		EffectiveZabbixAccess: user.HasZabbixPermission(),
	}
}
