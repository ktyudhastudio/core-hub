package whatsappdevices

import (
	"context"
	"log/slog"

	"go.laravel.com/db"

	"app/models"
	repo "app/repositories/whatsappdevices"
)

type Create struct {
	Devices  repo.Devices
	Provider Provider
}

// Execute stores the device and has the provider start it. The first device becomes the default.
func (u Create) Execute(ctx context.Context, device *models.WhatsAppDevice) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if device.IsDefault {
			if err := u.Devices.ClearDefault(ctx); err != nil {
				return err
			}
		} else {
			exists, err := u.Devices.HasDefault(ctx)
			if err != nil {
				return err
			}
			device.IsDefault = !exists
		}

		return u.Devices.Create(ctx, device)
	})
	if err != nil {
		return err
	}

	syncProvider(ctx, u.Provider)

	return nil
}

// syncProvider only speeds things up: a provider that is down picks the change up by itself later.
func syncProvider(ctx context.Context, provider Provider) {
	if err := provider.SyncDevices(ctx); err != nil {
		slog.WarnContext(ctx, "whatsapp provider could not sync devices", "error", err)
	}
}
