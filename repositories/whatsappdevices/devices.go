// Package whatsappdevices is the data layer for WhatsApp devices and their login (creds and signal keys).
package whatsappdevices

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
	"app/repositories/crud"
)

type Devices struct {
	crud.Repository[models.WhatsAppDevice]
}

func NewDevices() Devices {
	return Devices{crud.Repository[models.WhatsAppDevice]{RouteParam: "device"}}
}

func (Devices) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.WhatsAppDevice], error) {
	return model.Query[models.WhatsAppDevice]().OrderBy("created_at").OrderBy("id").Paginate(ctx, page)
}

func (Devices) Default(ctx context.Context) (models.WhatsAppDevice, error) {
	return model.Query[models.WhatsAppDevice]().Where("is_default", "=", true).First(ctx)
}

func (Devices) HasDefault(ctx context.Context) (bool, error) {
	return model.Query[models.WhatsAppDevice]().Where("is_default", "=", true).Exists(ctx)
}

func (Devices) ClearDefault(ctx context.Context) error {
	_, err := model.Query[models.WhatsAppDevice]().Where("is_default", "=", true).Update(ctx, db.Values{"is_default": false})

	return err
}

func (Devices) Enabled(ctx context.Context) ([]models.WhatsAppDevice, error) {
	return model.Query[models.WhatsAppDevice]().Where("enabled", "=", true).OrderBy("created_at").OrderBy("id").Get(ctx)
}

func (Devices) Find(ctx context.Context, id uuid.UUID) (models.WhatsAppDevice, error) {
	return model.Query[models.WhatsAppDevice]().Find(ctx, id)
}

// Lock reads the device and holds its row, so writes of one device run one after another. Call it in a transaction.
func (Devices) Lock(ctx context.Context, id uuid.UUID) (models.WhatsAppDevice, error) {
	return model.Query[models.WhatsAppDevice]().Where("id", "=", id).LockForUpdate().First(ctx)
}

// Lease hands the device to owner until expiresAt. A new owner starts counting its writes from zero.
func (Devices) Lease(ctx context.Context, device models.WhatsAppDevice, owner string, expiresAt time.Time) error {
	values := db.Values{"lease_owner": owner, "lease_expires_at": expiresAt}
	if device.LeaseOwner == nil || *device.LeaseOwner != owner {
		values["write_seq"] = 0
	}

	return set(ctx, device.ID, values)
}

func (Devices) Release(ctx context.Context, id uuid.UUID) error {
	return set(ctx, id, db.Values{"lease_owner": nil, "lease_expires_at": nil, "status": models.DeviceClosed})
}

// Set updates only the given columns, so it never overwrites what a concurrent request changed in the others.
func (Devices) Set(ctx context.Context, id uuid.UUID, values db.Values) error {
	return set(ctx, id, values)
}

func set(ctx context.Context, id uuid.UUID, values db.Values) error {
	_, err := model.Query[models.WhatsAppDevice]().Where("id", "=", id).Update(ctx, values)

	return err
}
