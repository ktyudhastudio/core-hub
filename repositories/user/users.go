package user

import (
	"app/models"
	"app/repositories/crud"
)

type Users struct {
	crud.Repository[models.User]
}

func NewUsers() Users {
	return Users{crud.Repository[models.User]{RouteParam: "user"}}
}
