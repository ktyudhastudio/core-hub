package login

import (
	"go.laravel.com/web"

	"app/handlers/api/service/whatsapp/provider"
	"app/responses"
	"app/usecases"
)

// Destroy forgets a device's creds and keys after a logout.
func Destroy(r *web.Request) *web.Response {
	id, err := provider.Device(r)
	if err != nil {
		return web.Fail(err)
	}
	by, err := provider.Writer(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).WhatsAppDevices.ClearLogin.Execute(r, id, by); err != nil {
		return provider.Fail(err)
	}

	return responses.Deleted()
}
