package apikeys

import (
	"context"

	"go.laravel.com/pagination"

	"app/models"
	keyrepo "app/repositories/auth/apikeys"
)

type List struct {
	Repo keyrepo.Repository
}

func (u List) Execute(ctx context.Context, userID int64, page pagination.Page) (*pagination.Paginator[models.AccessToken], error) {
	return u.Repo.Paginate(ctx, userID, page)
}
