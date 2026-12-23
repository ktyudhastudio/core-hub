package onetimepassword

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/models"
	onetimepasswordrepo "app/repositories/auth/onetimepassword"
	"app/utils/helpers/phone"
)

type Request struct {
	Repo     onetimepasswordrepo.Repository
	Lifetime time.Duration
}

// Execute makes a code for a registered number and returns it with the number to send it to.
// An unknown number returns no code, so the caller answers the same either way.
func (u Request) Execute(ctx context.Context, whatsapp string) (code, to string, err error) {
	to = phone.Normalize(whatsapp)

	user, err := u.Repo.FindUser(ctx, to)
	if db.IsNotFound(err) {
		return "", to, nil
	}
	if err != nil {
		return "", to, err
	}

	code, err = generate()
	if err != nil {
		return "", to, err
	}

	hashed, err := hash.Make(ctx, code)
	if err != nil {
		return "", to, fmt.Errorf("hash code: %w", err)
	}

	now := date.Now(ctx)
	if err := u.Repo.Create(ctx, &models.OneTimePassword{UserID: user.ID, Code: hashed, ExpiresAt: now.Add(u.Lifetime)}, now); err != nil {
		return "", to, fmt.Errorf("create code: %w", err)
	}

	return code, to, nil
}

func generate() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}
