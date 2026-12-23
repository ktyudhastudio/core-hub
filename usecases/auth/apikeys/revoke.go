package apikeys

import (
	"context"

	"go.laravel.com/date"

	"app/models"
	keyrepo "app/repositories/auth/apikeys"
)

type Revoke struct {
	Repo keyrepo.Repository
}

func (u Revoke) Execute(ctx context.Context, key *models.AccessToken) error {
	return u.Repo.Revoke(ctx, key, date.Now(ctx))
}
