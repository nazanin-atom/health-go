package units

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreUnit struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

func (f *StoreUnit) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.ParentID, model.Exists[models.Unit]()),
	)
}

type UpdateUnit struct {
	Name     validation.Sometimes[string] `json:"name"`
	ParentID validation.Sometimes[*int64] `json:"parent_id"`
}

func (f *UpdateUnit) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.ParentID, model.Exists[models.Unit]()),
	)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUnits()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreUnit]()
	if err != nil {
		return web.Fail(err)
	}

	unit := models.Unit{Name: form.Name, ParentID: form.ParentID, IsActive: true}
	if err := model.Create(r, &unit); err != nil {
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return web.Invalid("parent_id", "The selected parent does not exist.")
		}
		return web.Fail(err)
	}

	return web.Created(map[string]any{"success": true, "data": unit})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUnits()); err != nil {
		return web.Fail(err)
	}

	unit, err := model.FromRoute[models.Unit](r, "unit")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateUnit]()
	if err != nil {
		return web.Fail(err)
	}

	cycle := false
	err = db.Transaction(r, func(ctx context.Context) error {
		unit, err = model.Query[models.Unit]().WhereEq("id", unit.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		if parentID, present := form.ParentID.Get(); present && parentID != nil {
			cycle, err = createsParentCycle(ctx, unit.ID, *parentID)
			if err != nil || cycle {
				return err
			}
		}

		return model.Update(ctx, &unit, db.Values{
			"name":      form.Name,
			"parent_id": form.ParentID,
		})
	})
	if err != nil {
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return web.Invalid("parent_id", "The selected parent does not exist.")
		}
		return web.Fail(err)
	}
	if cycle {
		return web.JSON(map[string]string{
			"message": "Cannot set a descendant or self as parent (would create a cycle).",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	return web.JSON(map[string]any{"success": true, "data": unit})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUnits()); err != nil {
		return web.Fail(err)
	}

	unit, err := model.FromRoute[models.Unit](r, "unit")
	if err != nil {
		return web.Fail(err)
	}

	blockedByChildren := false
	blockers := map[string]int{}
	err = db.Transaction(r, func(ctx context.Context) error {
		unit, err = model.Query[models.Unit]().WhereEq("id", unit.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		children, err := model.Query[models.Unit]().WhereEq("parent_id", unit.ID).Count(ctx)
		if err != nil {
			return err
		}
		if children > 0 {
			blockedByChildren = true
			return nil
		}

		accounts, err := db.Table("user_units").WhereEq("unit_id", unit.ID).Count(ctx)
		if err != nil {
			return err
		}
		todos, err := db.Table("todos").WhereEq("unit_id", unit.ID).Count(ctx)
		if err != nil {
			return err
		}
		if accounts > 0 {
			blockers["accounts"] = accounts
		}
		if todos > 0 {
			blockers["todos"] = todos
		}
		if len(blockers) > 0 {
			return nil
		}

		return model.Delete(ctx, &unit)
	})
	if err != nil {
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return web.JSON(map[string]string{"message": "Cannot delete unit."}).
				WithStatus(http.StatusUnprocessableEntity)
		}
		return web.Fail(err)
	}
	if blockedByChildren {
		return web.JSON(map[string]string{"message": "Cannot delete unit with children."}).
			WithStatus(http.StatusUnprocessableEntity)
	}
	if len(blockers) > 0 {
		return web.JSON(map[string]any{
			"message":  "Cannot delete unit.",
			"blockers": blockers,
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	return web.JSON(map[string]bool{"success": true})
}

func createsParentCycle(ctx context.Context, unitID, parentID int64) (bool, error) {
	seen := make(map[int64]struct{})
	for currentID := parentID; ; {
		if currentID == unitID {
			return true, nil
		}
		if _, exists := seen[currentID]; exists {
			return true, nil
		}
		seen[currentID] = struct{}{}

		current, err := model.Query[models.Unit]().WhereEq("id", currentID).LockForUpdate().First(ctx)
		if err != nil {
			return false, err
		}
		if current.ParentID == nil {
			return false, nil
		}
		currentID = *current.ParentID
	}
}
