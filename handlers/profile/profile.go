package profile

import (
	"go.laravel.com/web"

	"app/models"
)

type userProfile struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Email        *string `json:"email"`
	IsSuperAdmin bool    `json:"is_super_admin"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return web.JSON(map[string]any{
		"data": userProfile{
			ID:           user.ID,
			Name:         user.Name,
			Email:        user.Email,
			IsSuperAdmin: user.IsSuperAdmin,
		},
	})
}
