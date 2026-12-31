package v1

import (
	"go.laravel.com/routing"

	"app/handlers/api/v1/auth/apikeys"
	"app/handlers/api/v1/auth/fcm/callback"
	"app/handlers/api/v1/auth/logout"
	"app/handlers/api/v1/auth/me"
	"app/handlers/api/v1/auth/onetimepassword/request"
	"app/handlers/api/v1/auth/onetimepassword/verify"
	"app/handlers/api/v1/auth/refresh"
	"app/handlers/api/v1/auth/register"
)

func authentication(route *routing.Router) {
	route.Post("/auth/register", register.Store)
	route.Post("/auth/otp/request", request.Store)
	route.Post("/auth/otp/verify", verify.Store)
	route.Post("/auth/refresh", refresh.Store)
}

func account(route *routing.Router) {
	route.Get("/auth/me", me.Show)
	route.Put("/auth/me", me.Update)
	route.Post("/auth/logout", logout.Destroy)
}

func fcm(route *routing.Router) {
	route.Post("/auth/fcm/callback", callback.Store)
}

func apiKeys(route *routing.Router) {
	route.Prefix("/auth").Name("auth.").Resource("api-keys", apikeys.Resource)
}
