package access

import (
	"app/models"
	"app/repositories/crud"
)

type Permissions struct {
	crud.Repository[models.Permission]
}

func NewPermissions() Permissions {
	return Permissions{crud.Repository[models.Permission]{RouteParam: "permission"}}
}
