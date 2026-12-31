package status

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/models"
	"app/responses"
	"app/usecases"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("whatsapp status")); err != nil {
		return web.Fail(err)
	}

	device, err := provider.Device(r)
	if err != nil {
		return provider.Fail(err)
	}

	status, err := usecases.From(r).WhatsApp.Status.Execute(r, device.ID)
	if err != nil {
		return provider.Fail(err)
	}

	return responses.Success(map[string]bool{"connected": status.Connected})
}
