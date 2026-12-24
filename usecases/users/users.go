// Package users holds the user use cases, one action per file.
package users

import (
	"app/models"
	userrepo "app/repositories/user"
	"app/usecases/crud"
)

type Usecases struct {
	List   ListUsers
	Find   crud.Find[models.User]
	Show   ShowUser
	Create CreateUser
	Update UpdateUser
	Delete crud.Delete[models.User]
	Grants ShowGrants
}

func New() Usecases {
	repo := userrepo.NewUsers()

	return Usecases{
		List:   ListUsers{Repo: repo},
		Find:   crud.Find[models.User]{Repo: repo},
		Show:   ShowUser{Repo: repo},
		Create: CreateUser{Repo: repo},
		Update: UpdateUser{Repo: repo},
		Delete: crud.Delete[models.User]{Repo: repo},
		Grants: ShowGrants{},
	}
}
