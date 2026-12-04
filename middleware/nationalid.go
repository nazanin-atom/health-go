package middleware

import (
	"go.laravel.com/web"

	"app/support/nationalid"
)

type NormalizeNationalID struct{}

func (NormalizeNationalID) Handle(r *web.Request, next web.Next) *web.Response {
	r.Transform(func(key string, value any) any {
		if id, ok := value.(string); ok && key == "national_id" {
			return nationalid.Normalize(id)
		}

		return value
	})

	return next(r)
}
