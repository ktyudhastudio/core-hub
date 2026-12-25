// Package whatsapp receives the webhook of the whatsapp-baileys service: POST /webhooks/whatsapp.
// It sits outside user authentication; the HMAC signature is what proves the sender.
package whatsapp

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"go.laravel.com/web"

	"app/usecases"
	"app/usecases/chats"
)

func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return failure(http.StatusBadRequest, "could not read the body")
	}

	uc := usecases.From(r).Chats

	switch err := uc.VerifyWebhook.Execute(time.Now(), r.Header.Get("X-Webhook-Timestamp"), r.Header.Get("X-Webhook-Signature"), body); {
	case errors.Is(err, chats.ErrWebhookDisabled):
		return failure(http.StatusServiceUnavailable, "webhook is disabled")
	case err != nil:
		return failure(http.StatusUnauthorized, err.Error())
	}

	var envelope chats.Envelope
	if err := json.Unmarshal(body, &envelope); err != nil || envelope.Event == "" {
		return failure(http.StatusUnprocessableEntity, "invalid webhook body")
	}

	deliveryID := r.Header.Get("X-Webhook-Id")
	if deliveryID == "" {
		deliveryID = envelope.ID
	}

	known, err := uc.RecordEvent.Execute(r, deliveryID, envelope)
	switch {
	case errors.Is(err, chats.ErrInvalidEvent):
		return failure(http.StatusUnprocessableEntity, "invalid "+envelope.Event+" event")
	case err != nil:
		return web.Fail(err)
	case !known:
		return web.JSON(map[string]string{"status": "success", "message": "ignored"}).WithStatus(http.StatusAccepted)
	}

	return web.JSON(map[string]string{"status": "success"}).WithStatus(http.StatusAccepted)
}

func failure(status int, message string) *web.Response {
	return web.JSON(map[string]string{"status": "error", "message": message}).WithStatus(status)
}
