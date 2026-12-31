package models

import (
	"time"
	"uuid"

	"go.laravel.com/crypt"
)

// Statuses the WhatsApp provider reports for a device.
const (
	DeviceConnecting = "connecting"
	DeviceOpen       = "open"
	DeviceClosed     = "close"
	DeviceLoggedOut  = "logged_out"
)

// WhatsAppDevice is one WhatsApp number. Creds is the provider's login, opaque to this service.
// The lease names the provider process that may run the device and write its login; WriteSeq is its last write.
type WhatsAppDevice struct {
	ID             uuid.UUID                `json:"id"`
	Name           string                   `json:"name"`
	JID            *string                  `json:"jid" db:"jid"`
	Status         string                   `json:"status" db:",default"`
	Enabled        bool                     `json:"enabled"`
	IsDefault      bool                     `json:"is_default"`
	Creds          *crypt.Encrypted[string] `json:"-"`
	LeaseOwner     *string                  `json:"-"`
	LeaseExpiresAt *time.Time               `json:"-"`
	WriteSeq       int64                    `json:"-"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`
}

// CurrentStatus is the reported status, or closed when no live provider process stands behind it.
func (d WhatsAppDevice) CurrentStatus(now time.Time) string {
	if d.Status != DeviceLoggedOut && (d.LeaseExpiresAt == nil || !d.LeaseExpiresAt.After(now)) {
		return DeviceClosed
	}

	return d.Status
}

func (WhatsAppDevice) TableName() string {
	return "whatsapp_devices"
}
