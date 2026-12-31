package whatsappdevices

import (
	"time"
	"uuid"

	"app/models"
)

type Device struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	JID       *string   `json:"jid"`
	Status    string    `json:"status"`
	Enabled   bool      `json:"enabled"`
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func New(device models.WhatsAppDevice) Device {
	return Device{ID: device.ID, Name: device.Name, JID: device.JID, Status: device.CurrentStatus(time.Now()), Enabled: device.Enabled,
		IsDefault: device.IsDefault, CreatedAt: device.CreatedAt, UpdatedAt: device.UpdatedAt}
}
