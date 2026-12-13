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
	"app/handlers/passwords"
	"app/handlers/profile"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/login", sessions.Create).Name("login")
	route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("login"))
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/profile", profile.Edit)
		route.Patch("/profile", profile.Update).Middleware(middleware.ThrottlePerMinute(5).WithBucket("profile"))
		route.Put("/profile/password", passwords.Update).Middleware(middleware.ThrottlePerMinute(5).WithBucket("password"))
		route.Get("/", keys.Index).Name("dashboard")
		route.Post("/keys", keys.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("key-generation"))
		route.Get("/keys/{key}", keys.Show)
		route.Patch("/keys/{key}", keys.Update)
		route.Delete("/keys/{key}", keys.Destroy)
		route.Post("/keys/{key}/download", downloads.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("downloads"))
		route.Post("/backups", backups.Store).Middleware(middleware.ThrottlePerMinute(3).WithBucket("backups"))
	})
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
