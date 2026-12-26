package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/adminusers"
	"app/handlers/apitokens"
	"app/handlers/dashboard"
	"app/handlers/sessions"
	"app/handlers/welcome"
	appmiddleware "app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).
			Middleware(appmiddleware.NormalizeNationalID{}, middleware.ThrottlePerMinute(5).WithBucket("login"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Post("/session/api-token", apitokens.Bootstrap).
			Name("session.api-token").
			Middleware(appmiddleware.NoStore{}, middleware.ThrottlePerMinute(10).WithBucket("web-api-token-bootstrap"))

		route.Get("/admin/users", adminusers.Index).Name("admin.users.index")
		route.Post("/admin/users", adminusers.Store).
			Name("admin.users.store").
			Middleware(appmiddleware.NormalizeNationalID{}, middleware.ThrottlePerMinute(10).WithBucket("admin-user-creation"))
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
