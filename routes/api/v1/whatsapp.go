package v1

import (
	"go.laravel.com/routing"

	"app/handlers/api/v1/whatsapp/media"
	"app/handlers/api/v1/whatsapp/messages"
)

func whatsapp(route *routing.Router) {
	route.Resource("whatsapp/messages", messages.Resource)
	route.Resource("whatsapp/media", media.Resource)
}
