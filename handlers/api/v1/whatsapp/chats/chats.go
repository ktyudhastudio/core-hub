package chats

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	whatsappresponse "app/responses/whatsapp"
	"app/usecases"
	"app/utils/helpers/paging"
)

var Resource = routing.Resource{Index: Index}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("whatsapp read")); err != nil {
		return web.Fail(err)
	}

	page := paging.Page(r)

	chats, err := usecases.From(r).Chats.ListChats.Execute(r, page, r.URL.Query().Get("search"))
	if err != nil {
		return web.Fail(err)
	}

	return responses.Paginated(chats, whatsappresponse.NewChat)
}
