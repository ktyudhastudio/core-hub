package whatsappdevices

import (
	"context"

	"app/models"
	repo "app/repositories/whatsappdevices"
)

type Delete struct {
	Devices  repo.Devices
	Provider Provider
}

// Execute unlinks the device from WhatsApp first: once its login is deleted nothing could unlink it any more,
// so a provider that is down fails the call and the device stays.
func (u Delete) Execute(ctx context.Context, device *models.WhatsAppDevice) error {
	if err := u.Provider.RemoveDevice(ctx, device.ID); err != nil {
		return err
	}

	return u.Devices.Delete(ctx, device)
}
