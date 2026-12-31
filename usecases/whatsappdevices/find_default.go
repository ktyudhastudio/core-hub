package whatsappdevices

import (
	"context"

	"go.laravel.com/db"

	"app/models"
	repo "app/repositories/whatsappdevices"
)

type FindDefault struct{ Devices repo.Devices }

// Execute gives the device used by calls that name none.
func (u FindDefault) Execute(ctx context.Context) (models.WhatsAppDevice, error) {
	device, err := u.Devices.Default(ctx)
	if db.IsNotFound(err) {
		return device, ErrNoDefault
	}

	return device, err
}
