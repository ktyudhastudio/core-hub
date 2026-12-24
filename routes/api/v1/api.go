package v1

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/api/v1/auth/tokens"
)

func Register(route *routing.Router) {
	authentication(route)

	route.Middleware(auth.Via(tokens.User)).Group(func(route *routing.Router) {
		account(route)
		fcm(route)
		apiKeys(route)
	})

	route.Middleware(auth.Via(tokens.UserOrKey)).Group(func(route *routing.Router) {
		user(route)
		whatsapp(route)
		cloudflareStorage(route)
		access(route)
	})
}
