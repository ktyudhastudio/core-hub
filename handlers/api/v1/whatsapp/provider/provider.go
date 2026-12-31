// Package provider finds the device a WhatsApp call acts as, and turns WhatsApp provider failures into HTTP responses.
package provider

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/models"
	"app/usecases"
	"app/usecases/whatsapp"
	"app/usecases/whatsappdevices"
)

// Device is the one named in the path, or the default device on routes that name none.
func Device(r *web.Request) (models.WhatsAppDevice, error) {
	devices := usecases.From(r).WhatsAppDevices
	if r.PathValue("device") != "" {
		return devices.Find.Execute(r)
	}

	return devices.Default.Execute(r)
}

// Fail answers 502 when the provider is unreachable or not connected, 422 (404 stays 404) with the provider's
// own message when it refused the call as invalid, and the usual error otherwise.
func Fail(err error) *web.Response {
	var rejected *whatsapp.Rejected
	if errors.As(err, &rejected) {
		status := http.StatusUnprocessableEntity
		if rejected.Status == http.StatusNotFound {
			status = http.StatusNotFound
		}
		return web.JSON(map[string]string{"status": "error", "message": rejected.Message}).WithStatus(status)
	}

	if errors.Is(err, whatsappdevices.ErrNoDefault) {
		return web.JSON(map[string]string{"status": "error", "message": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}

	if errors.Is(err, whatsapp.ErrUnavailable) {
		return web.JSON(map[string]string{"status": "error", "message": err.Error()}).WithStatus(http.StatusBadGateway)
	}

	return web.Fail(err)
}
