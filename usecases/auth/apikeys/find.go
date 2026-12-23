package apikeys

import (
	"context"

	"app/models"
	keyrepo "app/repositories/auth/apikeys"
)

type Find struct {
	Repo keyrepo.Repository
}

func (u Find) Execute(ctx context.Context, userID, id int64) (models.AccessToken, error) {
	return u.Repo.Find(ctx, userID, id)
}
