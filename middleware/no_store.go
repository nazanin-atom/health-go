package middleware

import "go.laravel.com/web"

// NoStore prevents API responses from being cached by browsers and intermediaries.
type NoStore struct{}

func (NoStore) Handle(r *web.Request, next web.Next) *web.Response {
	response := next(r)
	response.Header.Set("Cache-Control", "private, no-store, max-age=0")
	return response
}
