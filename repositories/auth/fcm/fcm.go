package fcm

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

// Upsert makes the device belong to this user alone: other users logged in on it stop receiving pushes.
func (Repository) Upsert(ctx context.Context, userID int64, deviceID string, values db.Values) (models.FCMToken, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.FCMToken, error) {
		if _, err := model.Query[models.FCMToken]().
			Where("device_id", "=", deviceID).
			Where("user_id", "!=", userID).
			Where("status", "=", models.FCMActive).
			Update(ctx, db.Values{"status": models.FCMInactive}); err != nil {
			return models.FCMToken{}, err
		}

		token, _, err := model.UpdateOrCreate[models.FCMToken](ctx,
			db.Values{"user_id": userID, "device_id": deviceID}, values)

		return token, err
	})
}

func (Repository) DeactivateDevice(ctx context.Context, userID int64, deviceID string, now time.Time) error {
	_, err := model.Query[models.FCMToken]().
		Where("user_id", "=", userID).
		Where("device_id", "=", deviceID).
		Where("status", "=", models.FCMActive).
		Update(ctx, db.Values{"status": models.FCMInactive, "last_used_at": now})

	return err
}
