package dashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	return Panel(r, "overview")
}

func Panel(r *web.Request, section string) *web.Response {
	user := models.CurrentUser(r)
	canManageUsers, err := auth.Can(r, models.ManageUsers())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Panel", inertia.Props{
		"name":           user.Name,
		"canManageUsers": canManageUsers,
		"isSuperAdmin":   user.IsSuperAdmin,
		"section":        section,
	})
}
