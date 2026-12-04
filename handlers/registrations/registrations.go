package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/nationalid"
)

type SignUp struct {
	Name                 string `json:"name"`
	NationalID           string `json:"national_id"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *SignUp) Rules() validation.Rules {
	f.NationalID = nationalid.Normalize(f.NationalID)

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.NationalID, rule.Required, rule.Digits(10), nationalid.ValidationRule(), model.Unique[models.User]("national_id")),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Auth/Register", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	nationalID := form.NationalID
	user := models.User{
		Name:       form.Name,
		NationalID: &nationalID,
		Password:   hashed,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
