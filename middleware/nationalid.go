package middleware

import (
	"go.laravel.com/web"

	"app/support/mobile"
	"app/support/nationalid"
)

type NormalizeNationalID struct{}

func (NormalizeNationalID) Handle(r *web.Request, next web.Next) *web.Response {
	r.Transform(func(key string, value any) any {
		if input, ok := value.(string); ok {
			switch key {
			case "national_id":
				return nationalid.Normalize(input)
			case "mobile":
				return mobile.Normalize(input)
			}
		}

		return value
	})

	return next(r)
}
