package devices

import (
	"uuid"

	"go.laravel.com/web"

	"app/models"
	"app/responses"
	"app/usecases"
)

type device struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// Index lists the devices the provider should be running.
func Index(r *web.Request) *web.Response {
	devices, err := usecases.From(r).WhatsAppDevices.ListEnabled.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(responses.Collection(devices, func(d models.WhatsAppDevice) device {
		return device{ID: d.ID, Name: d.Name}
	}))
}
