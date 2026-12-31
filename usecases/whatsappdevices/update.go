package whatsappdevices

import (
	"context"

	"go.laravel.com/db"

	"app/models"
	repo "app/repositories/whatsappdevices"
)

type Update struct {
	Devices  repo.Devices
	Provider Provider
}

// Changes are the fields to change; nil keeps a field. A default is replaced by making another device the default.
type Changes struct {
	Name        *string
	Enabled     *bool
	MakeDefault bool
}

func (u Update) Execute(ctx context.Context, device models.WhatsAppDevice, changes Changes) (models.WhatsAppDevice, error) {
	values := db.Values{}
	if changes.Name != nil {
		values["name"] = *changes.Name
	}
	if changes.Enabled != nil {
		values["enabled"] = *changes.Enabled
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if changes.MakeDefault && !device.IsDefault {
			if err := u.Devices.ClearDefault(ctx); err != nil {
				return err
			}
			values["is_default"] = true
		}
		if len(values) == 0 {
			return nil
		}

		return u.Devices.Set(ctx, device.ID, values)
	})
	if err != nil {
		return device, err
	}

	if changes.Enabled != nil && *changes.Enabled != device.Enabled {
		syncProvider(ctx, u.Provider)
	}

	return u.Devices.Find(ctx, device.ID)
}
