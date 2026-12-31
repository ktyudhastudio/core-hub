// Package service routes the API for our own services, outside user authentication and not part of the public contract.
package service

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/service/whatsapp/creds"
	"app/handlers/api/service/whatsapp/devices"
	"app/handlers/api/service/whatsapp/keys"
	"app/handlers/api/service/whatsapp/lease"
	"app/handlers/api/service/whatsapp/login"
	"app/handlers/api/service/whatsapp/provider"
	"app/handlers/api/service/whatsapp/status"
)

// WhatsApp is where the WhatsApp provider keeps its devices' logins. Linking a number writes hundreds of keys at once,
// hence the raised limits.
func WhatsApp(route *routing.Router) {
	route = route.Prefix("/whatsapp").Name("whatsapp.").
		Middleware(provider.Authenticate{}).
		Limits(web.Limits{Body: 16 << 20, Fields: web.NoLimit}).
		Where("device", routing.UUID)

	route.Get("/devices", devices.Index)
	route.Put("/devices/{device}/lease", lease.Update)
	route.Delete("/devices/{device}/lease", lease.Destroy)
	route.Get("/devices/{device}/creds", creds.Show)
	route.Put("/devices/{device}/creds", creds.Update)
	route.Post("/devices/{device}/keys/lookup", keys.Show)
	route.Put("/devices/{device}/keys", keys.Update)
	route.Delete("/devices/{device}/login", login.Destroy)
	route.Put("/devices/{device}/status", status.Update)
}
