// Package provider turns WhatsApp provider failures into HTTP responses.
package provider

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/usecases/whatsapp"
)

// Fail answers 502 when the provider is unreachable or not connected, and the usual error otherwise.
func Fail(err error) *web.Response {
	if errors.Is(err, whatsapp.ErrUnavailable) {
		return web.JSON(map[string]string{"status": "error", "message": err.Error()}).WithStatus(http.StatusBadGateway)
	}

	return web.Fail(err)
}
