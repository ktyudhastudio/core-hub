package whatsappdevices

import (
	"context"

	"app/models"
	repo "app/repositories/whatsappdevices"
)

type ListEnabled struct{ Devices repo.Devices }

// Execute lists the devices the provider should be running.
func (u ListEnabled) Execute(ctx context.Context) ([]models.WhatsAppDevice, error) {
	return u.Devices.Enabled(ctx)
}
