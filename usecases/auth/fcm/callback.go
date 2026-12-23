package fcm

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	fcmrepo "app/repositories/auth/fcm"
)

type Callback struct {
	Repo fcmrepo.Repository
}

type Device struct {
	FCMToken   string
	DeviceID   string
	Platform   string
	UserAgent  string
	AppVersion string
}

func (u Callback) Execute(ctx context.Context, userID int64, device Device) (models.FCMToken, error) {
	token, err := u.Repo.Upsert(ctx, userID, device.DeviceID, db.Values{
		"fcm_token":    device.FCMToken,
		"platform":     device.Platform,
		"user_agent":   device.UserAgent,
		"app_version":  optional(device.AppVersion),
		"status":       models.FCMActive,
		"last_used_at": date.Now(ctx),
	})
	if err != nil {
		return models.FCMToken{}, fmt.Errorf("save fcm token: %w", err)
	}

	return token, nil
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
