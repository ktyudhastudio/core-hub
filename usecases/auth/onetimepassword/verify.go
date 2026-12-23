package onetimepassword

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/models"
	onetimepasswordrepo "app/repositories/auth/onetimepassword"
	"app/utils/helpers/phone"
)

type Verify struct {
	Repo onetimepasswordrepo.Repository
}

// Execute spends the first live code that matches, so every device can hold its own.
func (u Verify) Execute(ctx context.Context, whatsapp, code string) (models.User, error) {
	now := date.Now(ctx)

	user, err := u.Repo.FindUser(ctx, phone.Normalize(whatsapp))
	if db.IsNotFound(err) {
		return models.User{}, ErrInvalidCode
	}
	if err != nil {
		return models.User{}, err
	}

	codes, err := u.Repo.Active(ctx, user.ID, now, maxAttempts)
	if err != nil {
		return models.User{}, err
	}

	for _, candidate := range codes {
		if !hash.Check(code, candidate.Code) {
			continue
		}

		spent, err := u.Repo.Consume(ctx, candidate.ID, now)
		if err != nil {
			return models.User{}, err
		}
		if spent {
			return user, nil
		}
	}

	ids := make([]int64, len(codes))
	for i, candidate := range codes {
		ids[i] = candidate.ID
	}

	if err := u.Repo.RecordFailure(ctx, ids); err != nil {
		return models.User{}, err
	}

	return models.User{}, ErrInvalidCode
}
