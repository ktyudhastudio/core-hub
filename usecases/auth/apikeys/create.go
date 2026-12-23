package apikeys

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/str"

	"app/models"
	keyrepo "app/repositories/auth/apikeys"
	"app/usecases/auth/tokens"
)

type Create struct {
	Repo     keyrepo.Repository
	Lifetime time.Duration
}

// Execute returns the key row and its secret. The token exists only in this answer; the database keeps its hash.
// A persistent key has no expiry and lives until it is revoked.
func (u Create) Execute(ctx context.Context, user models.User, label string, days int, persistent bool) (models.AccessToken, string, error) {
	lifetime := u.Lifetime
	if days > 0 {
		lifetime = time.Duration(days) * 24 * time.Hour
	}

	var expires *time.Time
	if !persistent {
		at := date.Now(ctx).Add(lifetime)
		expires = &at
	}

	secret := tokens.KeyPrefix + str.Random(40)
	key := models.AccessToken{
		UserID:    user.ID,
		Name:      models.APIKey,
		Label:     &label,
		Token:     tokens.Hash(secret),
		ExpiresAt: expires,
	}
	if err := u.Repo.Create(ctx, &key); err != nil {
		return models.AccessToken{}, "", fmt.Errorf("create api key: %w", err)
	}

	return key, secret, nil
}
