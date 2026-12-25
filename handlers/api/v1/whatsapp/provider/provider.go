// Package provider turns WhatsApp provider failures into HTTP responses.
package provider

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/usecases/whatsapp"
)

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

	if errors.Is(err, whatsapp.ErrUnavailable) {
		return web.JSON(map[string]string{"status": "error", "message": err.Error()}).WithStatus(http.StatusBadGateway)
	}

	return web.Fail(err)
}
