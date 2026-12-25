package v1

import (
	"go.laravel.com/routing"

	"app/handlers/api/v1/whatsapp/broadcasts"
	"app/handlers/api/v1/whatsapp/chats"
	chatmessages "app/handlers/api/v1/whatsapp/chats/messages"
	"app/handlers/api/v1/whatsapp/media"
	"app/handlers/api/v1/whatsapp/messages"
	"app/handlers/api/v1/whatsapp/status"
)

func whatsapp(route *routing.Router) {
	route.Resource("whatsapp/messages", messages.Resource)
	route.Post("/whatsapp/broadcasts", broadcasts.Store)
	route.Resource("whatsapp/media", media.Resource)
	route.Resource("whatsapp/chats", chats.Resource)
	route.Get("/whatsapp/chats/{jid}/messages", chatmessages.Index)
	route.Resource("whatsapp/status", status.Resource)
}
