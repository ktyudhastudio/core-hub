// Package messages lists the messages of one chat: GET /whatsapp/chats/{jid}/messages.
package messages

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	whatsappresponse "app/responses/whatsapp"
	"app/usecases"
	"app/usecases/chats"
)

const (
	defaultLimit = 30
	maxLimit     = 100
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("whatsapp read")); err != nil {
		return web.Fail(err)
	}

	query := r.URL.Query()
	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil || limit < 1 {
		limit = defaultLimit
	}

	messages, err := usecases.From(r).Chats.ListMessages.Execute(r, r.PathValue("jid"), min(limit, maxLimit), query.Get("before"))
	if errors.Is(err, chats.ErrInvalidCursor) {
		return web.JSON(map[string]string{"status": "error", "message": "before is not a valid cursor"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if err != nil {
		return web.Fail(err)
	}

	return responses.WithNextBefore(responses.Collection(messages.Items, whatsappresponse.NewMessage), messages.NextBefore)
}
