package v1

import (
	"go.laravel.com/routing"

	"app/handlers/api/v1/permissions"
	"app/handlers/api/v1/roles"
	rolepermissions "app/handlers/api/v1/roles/permissions"
	userroles "app/handlers/api/v1/users/roles"
)

func access(route *routing.Router) {
	route.Resource("roles", roles.Resource)
	route.Put("/roles/{role}/permissions", rolepermissions.Update)
	route.Resource("permissions", permissions.Resource)
	route.Put("/users/{user}/roles", userroles.Update)
}
