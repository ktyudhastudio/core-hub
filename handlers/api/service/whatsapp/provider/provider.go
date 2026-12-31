// Package provider holds what the internal WhatsApp endpoints share: who may call them, and how a call names itself.
// Only the WhatsApp provider service uses these endpoints; they carry the login of every device.
package provider

import (
	"errors"
	"net/http"
	"strconv"
	"uuid"

	"go.laravel.com/web"

	"app/usecases"
	"app/usecases/whatsappdevices"
)

// Authenticate lets in only the provider service.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	switch err := usecases.From(r).WhatsAppDevices.Authenticate.Execute(r.BearerToken()); {
	case errors.Is(err, whatsappdevices.ErrInternalAPIDisabled):
		return failure(http.StatusServiceUnavailable, err.Error())
	case err != nil:
		return failure(http.StatusUnauthorized, err.Error())
	}

	return next(r)
}

// Device reads the device id from the path; the route only lets UUIDs through.
func Device(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("device"))
}

// Owner is the calling process.
func Owner(r *web.Request) (string, error) {
	owner := r.Header.Get("X-Lease-Owner")
	if owner == "" || len(owner) > 100 {
		return "", web.Errorf(http.StatusBadRequest, "X-Lease-Owner is required")
	}

	return owner, nil
}

// Writer is the calling process with the number of this write.
func Writer(r *web.Request) (whatsappdevices.Writer, error) {
	owner, err := Owner(r)
	if err != nil {
		return whatsappdevices.Writer{}, err
	}

	seq, err := strconv.ParseInt(r.Header.Get("X-Write-Seq"), 10, 64)
	if err != nil || seq <= 0 {
		return whatsappdevices.Writer{}, web.Errorf(http.StatusBadRequest, "X-Write-Seq must be a positive number")
	}

	return whatsappdevices.Writer{Owner: owner, Seq: seq}, nil
}

// Fail answers 409 when the caller does not hold the device's lease, and the usual error otherwise.
func Fail(err error) *web.Response {
	if errors.Is(err, whatsappdevices.ErrLeaseHeld) {
		return failure(http.StatusConflict, err.Error())
	}

	return web.Fail(err)
}

func failure(status int, message string) *web.Response {
	return web.JSON(map[string]string{"status": "error", "message": message}).WithStatus(status)
}
