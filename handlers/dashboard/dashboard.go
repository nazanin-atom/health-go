package dashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	canManageUsers, err := auth.Can(r, models.ManageUsers())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"name":           user.Name,
		"canManageUsers": canManageUsers,
	})
}
