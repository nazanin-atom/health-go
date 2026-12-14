package persons

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const defaultPerPage = 20

var sortableColumns = map[string]bool{
	"n_code":     true,
	"f_name":     true,
	"l_name":     true,
	"created_at": true,
	"u_id":       true,
}

type PersonFilters struct {
	Search  string `json:"search"`
	UnitID  string `json:"unit_id"`
	SematID string `json:"semat_id"`
	SortBy  string `json:"sort_by"`
	SortDir string `json:"sort_dir"`
	PerPage string `json:"per_page"`
}

type StorePerson struct {
	NCode string  `json:"n_code"`
	FName string  `json:"f_name"`
	LName string  `json:"l_name"`
	UID   int64   `json:"u_id"`
	Phone *string `json:"phone"`
}

func (f *StorePerson) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NCode, rule.Required, rule.Size(10), model.Unique[models.Person]()),
		rule.Field(&f.FName, rule.Required, rule.Max(255)),
		rule.Field(&f.LName, rule.Required, rule.Max(255)),
		rule.Field(&f.UID, rule.Required, model.Exists[models.Unit]()),
		rule.Field(&f.Phone, rule.Max(20)),
	)
}

type UpdatePerson struct {
	NCode validation.Sometimes[string]  `json:"n_code"`
	FName validation.Sometimes[string]  `json:"f_name"`
	LName validation.Sometimes[string]  `json:"l_name"`
	UID   validation.Sometimes[int64]   `json:"u_id"`
	Phone validation.Sometimes[*string] `json:"phone"`
}

func (f *UpdatePerson) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FName, rule.Required, rule.Max(255)),
		rule.Field(&f.LName, rule.Required, rule.Max(255)),
		rule.Field(&f.UID, rule.Required, model.Exists[models.Unit]()),
		rule.Field(&f.Phone, rule.Max(20)),
	)
}

func Index(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}

	var filters PersonFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if filters.SematID != "" {
		return web.Invalid("semat_id", "This filter is not available in the current API pilot.")
	}

	perPage := defaultPerPage
	if filters.PerPage != "" {
		value, err := strconv.Atoi(filters.PerPage)
		if err != nil || value < 1 || value > 100 {
			return web.Invalid("per_page", "The per_page field must be between 1 and 100.")
		}
		perPage = value
	}

	query := model.Query[models.Person]()
	if filters.UnitID != "" {
		unitID, err := strconv.ParseInt(filters.UnitID, 10, 64)
		if err != nil {
			return web.Invalid("unit_id", "The unit_id field must be an integer.")
		}
		query = query.WhereEq("u_id", unitID)
	}

	if filters.Search != "" {
		term := "%" + filters.Search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Person]) *model.Builder[models.Person] {
			return q.WhereLike("n_code", term, false).
				OrWhereLike("f_name", term, false).
				OrWhereLike("l_name", term, false)
		})
	}

	sortBy := filters.SortBy
	if !sortableColumns[sortBy] {
		sortBy = "n_code"
	}
	sortDir := strings.ToLower(filters.SortDir)
	if sortDir != "desc" {
		sortDir = "asc"
	}

	if sortDir == "desc" {
		query = query.OrderByDesc(sortBy)
	} else {
		query = query.OrderBy(sortBy)
	}
	query = query.OrderBy("id")

	page, err := query.Paginate(r, r.Page(perPage))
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

func Show(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}

	person, err := model.FromRoute[models.Person](r, "person")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": person})
}

func Store(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}

	form, err := r.Validate[StorePerson]()
	if err != nil {
		return web.Fail(err)
	}

	person := models.Person{
		NCode: form.NCode,
		FName: form.FName,
		LName: form.LName,
		UID:   form.UID,
		Phone: form.Phone,
	}
	if err := model.Create(r, &person); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("n_code", "The n_code has already been taken.")
		}
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return web.Invalid("u_id", "The selected unit does not exist.")
		}
		return web.Fail(err)
	}

	return web.Created(map[string]any{"success": true, "data": person})
}

func Update(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}

	person, err := model.FromRoute[models.Person](r, "person")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePerson]()
	if err != nil {
		return web.Fail(err)
	}
	if nCode, present := form.NCode.Get(); present && nCode != person.NCode {
		return web.Invalid("n_code", "n_code cannot be changed.")
	}

	if err := model.Update(r, &person, db.Values{
		"f_name": form.FName,
		"l_name": form.LName,
		"u_id":   form.UID,
		"phone":  form.Phone,
	}); err != nil {
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return web.Invalid("u_id", "The selected unit does not exist.")
		}
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"success": true, "data": person})
}

func Destroy(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}

	person, err := model.FromRoute[models.Person](r, "person")
	if err != nil {
		return web.Fail(err)
	}

	linkedAccount, err := db.Table("users").WhereEq("national_id", person.NCode).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if linkedAccount {
		return web.JSON(map[string]string{
			"message": "Cannot delete person: a user account is linked to this n_code.",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	if err := model.Delete(r, &person); err != nil {
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return web.JSON(map[string]string{
				"message": "Cannot delete person while related records exist.",
			}).WithStatus(http.StatusUnprocessableEntity)
		}
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"success": true})
}

func authorize(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManagePersons()); err != nil {
		return web.Fail(err)
	}

	return nil
}
