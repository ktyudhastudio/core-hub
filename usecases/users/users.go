// Package users holds the user use cases, one action per file.
package users

import (
	"app/models"
	userrepo "app/repositories/user"
	"app/usecases/crud"
)

type Usecases struct {
	List   crud.List[models.User]
	Find   crud.Find[models.User]
	Create CreateUser
	Update UpdateUser
	Delete crud.Delete[models.User]
}

func New() Usecases {
	repo := userrepo.NewUsers()

	return Usecases{
		List:   crud.List[models.User]{Repo: repo},
		Find:   crud.Find[models.User]{Repo: repo},
		Create: CreateUser{Repo: repo},
		Update: UpdateUser{Repo: repo},
		Delete: crud.Delete[models.User]{Repo: repo},
	}
}
