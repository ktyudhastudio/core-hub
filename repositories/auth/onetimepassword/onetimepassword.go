package onetimepassword

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Repository struct{}

func New() Repository {
	return Repository{}
}

func (Repository) FindUser(ctx context.Context, whatsapp string) (models.User, error) {
	return model.Query[models.User]().Where("whatsapp", "=", whatsapp).First(ctx)
}

// Create stores a new code and clears the user's spent ones.
func (Repository) Create(ctx context.Context, code *models.OneTimePassword, now time.Time) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.OneTimePassword]().Where("user_id", "=", code.UserID).Where("expires_at", "<", now).Delete(ctx); err != nil {
			return err
		}
		if _, err := model.Query[models.OneTimePassword]().Where("user_id", "=", code.UserID).WhereNotNull("used_at").Delete(ctx); err != nil {
			return err
		}

		return model.Create(ctx, code)
	})
}

func (Repository) Active(ctx context.Context, userID int64, now time.Time, maxAttempts int) ([]models.OneTimePassword, error) {
	return model.Query[models.OneTimePassword]().
		Where("user_id", "=", userID).
		WhereNull("used_at").
		Where("expires_at", ">", now).
		Where("attempts", "<", maxAttempts).
		Latest("id").
		Get(ctx)
}

// Consume spends a code once, even when two requests race with it.
func (Repository) Consume(ctx context.Context, id int64, now time.Time) (bool, error) {
	spent, err := model.Query[models.OneTimePassword]().
		Where("id", "=", id).
		WhereNull("used_at").
		Update(ctx, db.Values{"used_at": now})

	return spent > 0, err
}

func (Repository) RecordFailure(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}

	_, err := model.Query[models.OneTimePassword]().WhereIn("id", ids).Increment(ctx, "attempts", 1)

	return err
}
