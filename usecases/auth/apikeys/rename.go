package apikeys

import (
	"context"

	"app/models"
	keyrepo "app/repositories/auth/apikeys"
)

type Rename struct {
	Repo keyrepo.Repository
}

func (u Rename) Execute(ctx context.Context, key *models.AccessToken, label string) error {
	return u.Repo.SetLabel(ctx, key, label)
}
