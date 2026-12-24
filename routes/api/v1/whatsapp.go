package v1

import (
	"go.laravel.com/routing"

	"app/handlers/api/v1/whatsapp/broadcasts"
	"app/handlers/api/v1/whatsapp/chats"
	"app/handlers/api/v1/whatsapp/media"
	"app/handlers/api/v1/whatsapp/messages"
	"app/handlers/api/v1/whatsapp/status"
)

func whatsapp(route *routing.Router) {
	route.Resource("whatsapp/messages", messages.Resource)
	route.Resource("whatsapp/chats", chats.Resource)
	route.Post("/whatsapp/broadcasts", broadcasts.Store)
	route.Get("/whatsapp/broadcasts/{broadcast}", broadcasts.Show)
	route.Resource("whatsapp/media", media.Resource)
	route.Resource("whatsapp/status", status.Resource)
}
