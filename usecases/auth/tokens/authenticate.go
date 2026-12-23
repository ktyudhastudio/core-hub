package tokens

import (
	"context"

	"go.laravel.com/date"

	"app/models"
	tokenrepo "app/repositories/auth/tokens"
)

type Authenticate struct {
	Repo   tokenrepo.Repository
	Signer Signer
}

func (u Authenticate) Execute(ctx context.Context, token string) (models.User, error) {
	jti, err := u.Signer.Parse(token)
	if err != nil {
		return models.User{}, err
	}

	return u.Repo.FindUser(ctx, hash(jti), date.Now(ctx))
}
