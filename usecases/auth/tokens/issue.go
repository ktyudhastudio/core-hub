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

// Execute signs a JWT whose jti keys a revocable row; device carries the name and device ID to keep.
func (u Issue) Execute(ctx context.Context, user models.User, device models.AccessToken) (Pair, error) {
	now := date.Now(ctx)
	jti, refreshToken := str.Random(40), str.Random(40)

	access := models.AccessToken{
		UserID:    user.ID,
		Name:      device.Name,
		DeviceID:  device.DeviceID,
		Token:     hash(jti),
		ExpiresAt: now.Add(u.AccessLifetime),
	}
	refresh := models.RefreshToken{Token: hash(refreshToken), ExpiresAt: now.Add(u.RefreshLifetime)}

	if err := u.Repo.CreatePair(ctx, &access, &refresh); err != nil {
		return Pair{}, fmt.Errorf("create token pair: %w", err)
	}

	token, err := u.Signer.Sign(jti, user.AuthIdentifier(), access.ExpiresAt)
	if err != nil {
		return Pair{}, fmt.Errorf("sign token: %w", err)
	}

	return Pair{Token: token, RefreshToken: refreshToken, ExpiresIn: int64(u.AccessLifetime.Seconds())}, nil
}
