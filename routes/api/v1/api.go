package v1

import "go.laravel.com/routing"

func Register(route *routing.Router) {
	user(route)
	whatsapp(route)
	cloudflareStorage(route)
}
