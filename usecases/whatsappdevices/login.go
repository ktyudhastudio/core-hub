package whatsappdevices

import (
	"context"
	"uuid"

	"go.laravel.com/crypt"
	"go.laravel.com/db"

	"app/models"
	repo "app/repositories/whatsappdevices"
)

type ReadCreds struct{ Devices repo.Devices }

// Execute gives the stored creds, or nil for a device that is not linked yet.
func (u ReadCreds) Execute(ctx context.Context, id uuid.UUID, owner string) (*string, error) {
	device, err := owned(ctx, u.Devices, id, owner)
	if err != nil || device.Creds == nil {
		return nil, err
	}

	return &device.Creds.Value, nil
}

type WriteCreds struct{ Devices repo.Devices }

func (u WriteCreds) Execute(ctx context.Context, id uuid.UUID, by Writer, creds string) error {
	return write(ctx, u.Devices, id, by, func(ctx context.Context) error {
		return u.Devices.Set(ctx, id, db.Values{"creds": crypt.NewEncrypted(creds)})
	})
}

type ReadKeys struct {
	Devices repo.Devices
	Keys    repo.AuthKeys
}

func (u ReadKeys) Execute(ctx context.Context, id uuid.UUID, owner, kind string, ids []string) (map[string]string, error) {
	if _, err := owned(ctx, u.Devices, id, owner); err != nil {
		return nil, err
	}

	return u.Keys.Read(ctx, id, kind, ids)
}

type WriteKeys struct {
	Devices repo.Devices
	Keys    repo.AuthKeys
}

// Execute stores and deletes (by type) keys together: keys that belong to one step must never be saved in part.
func (u WriteKeys) Execute(ctx context.Context, id uuid.UUID, by Writer, set []repo.AuthKey, deleted map[string][]string) error {
	return write(ctx, u.Devices, id, by, func(ctx context.Context) error {
		if err := u.Keys.Upsert(ctx, id, set); err != nil {
			return err
		}
		for kind, ids := range deleted {
			if err := u.Keys.Delete(ctx, id, kind, ids); err != nil {
				return err
			}
		}

		return nil
	})
}

type ClearLogin struct {
	Devices repo.Devices
	Keys    repo.AuthKeys
}

// Execute forgets the login after a logout, so the device has to be linked again.
func (u ClearLogin) Execute(ctx context.Context, id uuid.UUID, by Writer) error {
	return write(ctx, u.Devices, id, by, func(ctx context.Context) error {
		if err := u.Keys.Clear(ctx, id); err != nil {
			return err
		}

		return u.Devices.Set(ctx, id, db.Values{"creds": nil, "jid": nil, "status": models.DeviceLoggedOut})
	})
}

type ReportStatus struct{ Devices repo.Devices }

// Execute records the connection as the lease owner sees it. A nil jid keeps the known one.
func (u ReportStatus) Execute(ctx context.Context, id uuid.UUID, by Writer, status string, jid *string) error {
	return write(ctx, u.Devices, id, by, func(ctx context.Context) error {
		values := db.Values{"status": status}
		if jid != nil {
			values["jid"] = *jid
		}

		return u.Devices.Set(ctx, id, values)
	})
}

func owned(ctx context.Context, devices repo.Devices, id uuid.UUID, owner string) (models.WhatsAppDevice, error) {
	device, err := devices.Find(ctx, id)
	if err == nil && !ownedBy(device, owner) {
		err = ErrLeaseHeld
	}

	return device, err
}
