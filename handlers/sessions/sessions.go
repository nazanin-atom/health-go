package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/support/nationalid"
)

type Credentials struct {
	NationalID string `json:"national_id"`
	Password   string `json:"password"`
}

func (f *Credentials) Rules() validation.Rules {
	f.NationalID = nationalid.Normalize(f.NationalID)

	return validation.For(f,
		rule.Field(&f.NationalID, rule.Required, rule.Digits(10), nationalid.ValidationRule()),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.NationalID, form.Password, false); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
