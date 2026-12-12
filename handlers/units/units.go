package units

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	query := model.Query[models.Unit]()

	if !user.IsSuperAdmin {
		unitIDs, err := db.Table("user_units").
			WhereEq("user_id", user.ID).
			Pluck[int64](r, "unit_id")
		if err != nil {
			return web.Fail(err)
		}

		query = query.WhereIn("id", unitIDs)
	}

	units, err := query.OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": units})
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	query := model.Query[models.Unit]()

	if !user.IsSuperAdmin {
		unitIDs, err := db.Table("user_units").
			WhereEq("user_id", user.ID).
			Pluck[int64](r, "unit_id")
		if err != nil {
			return web.Fail(err)
		}

		query = query.WhereIn("id", unitIDs)
	}

	unit, err := query.FromRoute(r, "unit")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": unit})
}
