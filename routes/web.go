package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/backups"
	"app/handlers/downloads"
	"app/handlers/keys"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/login", sessions.Create).Name("login")
	route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("login"))
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/", keys.Index).Name("dashboard")
		route.Post("/keys", keys.Store)
		route.Get("/keys/{key}", keys.Show)
		route.Patch("/keys/{key}", keys.Update)
		route.Delete("/keys/{key}", keys.Destroy)
		route.Post("/keys/{key}/download", downloads.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("downloads"))
		route.Post("/backups", backups.Store).Middleware(middleware.ThrottlePerMinute(3).WithBucket("backups"))
	})
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
