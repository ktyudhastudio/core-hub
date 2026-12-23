package v1

import (
	"go.laravel.com/routing"

	"app/handlers/api/v1/auth/login"
	"app/handlers/api/v1/auth/logout"
	"app/handlers/api/v1/auth/me"
)

func authentication(route *routing.Router) {
	route.Post("/auth/login", login.Store).Name("login")
}

func account(route *routing.Router) {
	route.Get("/auth/me", me.Show)
	route.Delete("/auth/logout", logout.Destroy)
}
