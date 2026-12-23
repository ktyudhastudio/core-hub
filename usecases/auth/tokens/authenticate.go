package tokens

import (
	"context"
	"strings"

	"go.laravel.com/date"

	"app/models"
	tokenrepo "app/repositories/auth/tokens"
)

type Authenticate struct {
	Repo   tokenrepo.Repository
	Signer Signer
}

// KeyPrefix marks an API key: an opaque random string looked up by hash, where a login is a signed JWT.
const KeyPrefix = "chk_"

// Execute returns the user a live token belongs to, and the name that says what the token is for.
func (u Authenticate) Execute(ctx context.Context, token string) (models.User, string, error) {
	secret := token
	if !strings.HasPrefix(token, KeyPrefix) {
		jti, err := u.Signer.Parse(token)
		if err != nil {
			return models.User{}, "", err
		}

		secret = jti
	}

	access, err := u.Repo.FindActive(ctx, Hash(secret), date.Now(ctx))
	if err != nil {
		return models.User{}, "", err
	}

	user, err := u.Repo.FindUser(ctx, access.UserID)

	return user, access.Name, err
}
