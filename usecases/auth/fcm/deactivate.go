package fcm

import (
	"context"

	"go.laravel.com/date"

	fcmrepo "app/repositories/auth/fcm"
)

type Deactivate struct {
	Repo fcmrepo.Repository
}

func (u Deactivate) Execute(ctx context.Context, userID int64, deviceID string) error {
	return u.Repo.DeactivateDevice(ctx, userID, deviceID, date.Now(ctx))
}
