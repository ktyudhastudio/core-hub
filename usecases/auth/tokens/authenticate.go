package tokens

import (
	"context"
	"strings"
	"time"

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

	now := date.Now(ctx)
	access, err := u.Repo.FindActive(ctx, Hash(secret), now)
	if err != nil {
		return models.User{}, "", err
	}

	// A key may be used many times a second, so write only when the last mark is stale.
	if access.Name == models.APIKey && (access.LastUsedAt == nil || now.Sub(*access.LastUsedAt) > time.Minute) {
		if err := u.Repo.Touch(ctx, &access, now); err != nil {
			return models.User{}, "", err
		}
	}

	user, err := u.Repo.FindUser(ctx, access.UserID)

	return user, access.Name, err
}
