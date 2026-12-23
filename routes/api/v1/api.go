package v1

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/api/v1/auth/tokens"
)

func Register(route *routing.Router) {
	authentication(route)
	whatsapp(route)

	route.Middleware(auth.Via(tokens.User)).Group(func(route *routing.Router) {
		account(route)
		fcm(route)
		user(route)
		cloudflareStorage(route)
	})
}
