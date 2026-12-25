package chats

import (
	"go.laravel.com/auth"
	"go.laravel.com/pagination"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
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

	chats, err := usecases.From(r).WhatsApp.ListChats.Execute(r, r.URL.Query().Get("search"), page.Number, page.Size)
	if err != nil {
		return provider.Fail(err)
	}

	return responses.Paginated(pagination.New(chats.Items, chats.Total, page), whatsappresponse.NewChat)
}
