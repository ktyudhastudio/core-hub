package v1

import (
	"go.laravel.com/routing"

	"app/handlers/api/v1/users"
)

func user(route *routing.Router) {
	route.Resource("users", users.Resource)
}
