package tokens

import (
	"context"

	"go.laravel.com/date"

	tokenrepo "app/repositories/auth/tokens"
)

type Revoke struct {
	Repo   tokenrepo.Repository
	Signer Signer
}

func (u Revoke) Execute(ctx context.Context, token string) error {
	jti, err := u.Signer.Parse(token)
	if err != nil {
		return err
	}

	access, err := u.Repo.FindByHash(ctx, Hash(jti))
	if err != nil {
		return err
	}

	return u.Repo.Revoke(ctx, access.ID, date.Now(ctx))
}
