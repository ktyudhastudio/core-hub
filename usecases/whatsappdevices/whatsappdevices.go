// Package whatsappdevices holds the use cases for WhatsApp devices (one per number) and for the login the
// WhatsApp provider keeps here. The provider has no database: it reads and writes its login over the internal API.
package whatsappdevices

import (
	"context"
	"errors"
	"uuid"

	"app/models"
	repo "app/repositories/whatsappdevices"
	"app/usecases/crud"
)

var (
	// ErrNoDefault means a call named no device and none is marked as the default.
	ErrNoDefault = errors.New("no default whatsapp device; create one or name a device")
	// ErrLeaseHeld means another provider process runs the device, so the caller may neither run it nor write its login.
	ErrLeaseHeld = errors.New("whatsapp device is leased to another process")
)

// Provider is what managing devices needs from the WhatsApp provider.
type Provider interface {
	// SyncDevices asks the provider to start and stop sockets now; it also does so by itself on a timer.
	SyncDevices(ctx context.Context) error
	// RemoveDevice unlinks the device from WhatsApp and stops it.
	RemoveDevice(ctx context.Context, device uuid.UUID) error
}

type Usecases struct {
	List    crud.List[models.WhatsAppDevice]
	Find    crud.Find[models.WhatsAppDevice]
	Default FindDefault
	Create  Create
	Update  Update
	Delete  Delete

	Authenticate Authenticate
	ListEnabled  ListEnabled
	AcquireLease AcquireLease
	ReleaseLease ReleaseLease
	ReadCreds    ReadCreds
	WriteCreds   WriteCreds
	ReadKeys     ReadKeys
	WriteKeys    WriteKeys
	ClearLogin   ClearLogin
	ReportStatus ReportStatus
}

// New wires the use cases. A blank token turns the internal API off.
func New(provider Provider, token string) Usecases {
	devices, keys := repo.NewDevices(), repo.NewAuthKeys()

	return Usecases{
		List:    crud.List[models.WhatsAppDevice]{Repo: devices},
		Find:    crud.Find[models.WhatsAppDevice]{Repo: devices},
		Default: FindDefault{Devices: devices},
		Create:  Create{Devices: devices, Provider: provider},
		Update:  Update{Devices: devices, Provider: provider},
		Delete:  Delete{Devices: devices, Provider: provider},

		Authenticate: Authenticate{Token: token},
		ListEnabled:  ListEnabled{Devices: devices},
		AcquireLease: AcquireLease{Devices: devices},
		ReleaseLease: ReleaseLease{Devices: devices},
		ReadCreds:    ReadCreds{Devices: devices},
		WriteCreds:   WriteCreds{Devices: devices},
		ReadKeys:     ReadKeys{Devices: devices, Keys: keys},
		WriteKeys:    WriteKeys{Devices: devices, Keys: keys},
		ClearLogin:   ClearLogin{Devices: devices, Keys: keys},
		ReportStatus: ReportStatus{Devices: devices},
	}
}
