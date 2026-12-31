package lease

import (
	"time"

	"go.laravel.com/web"

	"app/handlers/api/service/whatsapp/provider"
	"app/responses"
	"app/usecases"
)

// Update takes or renews the lease of a device.
func Update(r *web.Request) *web.Response {
	id, err := provider.Device(r)
	if err != nil {
		return web.Fail(err)
	}
	owner, err := provider.Owner(r)
	if err != nil {
		return web.Fail(err)
	}

	expiresAt, err := usecases.From(r).WhatsAppDevices.AcquireLease.Execute(r, id, owner)
	if err != nil {
		return provider.Fail(err)
	}

	return responses.Success(map[string]time.Time{"expires_at": expiresAt})
}

func Destroy(r *web.Request) *web.Response {
	id, err := provider.Device(r)
	if err != nil {
		return web.Fail(err)
	}
	owner, err := provider.Owner(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).WhatsAppDevices.ReleaseLease.Execute(r, id, owner); err != nil {
		return provider.Fail(err)
	}

	return responses.Deleted()
}
