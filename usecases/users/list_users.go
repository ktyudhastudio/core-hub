package users

import (
	"context"

	"go.laravel.com/pagination"

	"app/models"
	userrepo "app/repositories/user"
)

type ListUsers struct {
	Repo userrepo.Users
}

func (u ListUsers) Execute(ctx context.Context, page pagination.Page, filters userrepo.Filters) (*pagination.Paginator[models.User], error) {
	return u.Repo.Search(ctx, page, filters)
}
