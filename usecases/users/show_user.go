package users

import (
	"go.laravel.com/model"

	"app/models"
	userrepo "app/repositories/user"
)

type ShowUser struct {
	Repo userrepo.Users
}

func (u ShowUser) Execute(r model.Request, relations []string) (models.User, error) {
	return u.Repo.FindWith(r, relations)
}
