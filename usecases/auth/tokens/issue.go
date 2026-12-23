package tokens

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/str"

	"app/models"
	tokenrepo "app/repositories/auth/tokens"
)

type Issue struct {
	Repo            tokenrepo.Repository
	Signer          Signer
	AccessLifetime  time.Duration
	RefreshLifetime time.Duration
}

// Execute signs a JWT whose jti keys a revocable row. The token is always a user access token; device carries the device ID to keep.
func (u Issue) Execute(ctx context.Context, user models.User, device models.AccessToken) (Pair, error) {
	now := date.Now(ctx)
	jti, refreshToken := str.Random(40), str.Random(40)

	expiresAt := now.Add(u.AccessLifetime)
	access := models.AccessToken{
		UserID:    user.ID,
		Name:      models.UserAccessToken,
		DeviceID:  device.DeviceID,
		Token:     Hash(jti),
		ExpiresAt: &expiresAt,
	}
	refresh := models.RefreshToken{Token: Hash(refreshToken), ExpiresAt: now.Add(u.RefreshLifetime)}

	if err := u.Repo.CreatePair(ctx, &access, &refresh); err != nil {
		return Pair{}, fmt.Errorf("create token pair: %w", err)
	}

	token, err := u.Signer.Sign(jti, user.AuthIdentifier(), expiresAt)
	if err != nil {
		return Pair{}, fmt.Errorf("sign token: %w", err)
	}

	return Pair{Token: token, RefreshToken: refreshToken, ExpiresIn: int64(u.AccessLifetime.Seconds())}, nil
}
