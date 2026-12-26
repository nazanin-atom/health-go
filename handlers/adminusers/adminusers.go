package adminusers

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/models"
	"app/support/mobile"
	"app/support/nationalid"
)

type CreateUser struct {
	Name                 string  `json:"name"`
	NationalID           string  `json:"national_id"`
	Mobile               *string `json:"mobile"`
	Password             string  `json:"password"`
	PasswordConfirmation string  `json:"password_confirmation"`
}

type UserSummary struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	IsSuperAdmin bool   `json:"is_super_admin"`
}

func (CreateUser) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.ManageUsers())
}

func (f *CreateUser) Rules() validation.Rules {
	f.NationalID = nationalid.Normalize(f.NationalID)
	if f.Mobile != nil {
		normalized := mobile.Normalize(*f.Mobile)
		f.Mobile = &normalized
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.NationalID, rule.Required, rule.Digits(10), nationalid.ValidationRule(), model.Unique[models.User]("national_id")),
		rule.Field(&f.Mobile, mobile.ValidationRule()),
		rule.Field(&f.Password, rule.Required, rule.Min(12), hash.Password, rule.Confirmed),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	return dashboard.Panel(r, "users")
}

func APIIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	list, err := model.Query[models.User]().OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	users := make([]UserSummary, 0, len(list))
	for _, user := range list {
		users = append(users, summary(user))
	}
	return web.JSON(map[string]any{"data": users})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateUser]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := create(r, &form); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "حساب کاربری با موفقیت ساخته شد.")

	return web.RedirectRoute("admin.users.index")
}

func APIStore(r *web.Request) *web.Response {
	form, err := r.Validate[CreateUser]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := create(r, &form)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"data": summary(*user)})
}

func summary(user models.User) UserSummary {
	return UserSummary{ID: user.ID, Name: user.Name, IsSuperAdmin: user.IsSuperAdmin}
}

func create(r *web.Request, form *CreateUser) (*models.User, error) {
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return nil, err
	}

	nationalID := form.NationalID
	user := models.User{
		Name:         form.Name,
		NationalID:   &nationalID,
		Mobile:       form.Mobile,
		Password:     hashed,
		IsSuperAdmin: false,
	}
	if err := model.Create(r, &user); err != nil {
		return nil, err
	}

	return &user, nil
}
