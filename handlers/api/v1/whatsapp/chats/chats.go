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

// Index lists conversations built from the CORE message log: one per recipient, newest first.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("whatsapp read")); err != nil {
		return web.Fail(err)
	}

	page, err := usecases.From(r).WhatsApp.ListChats.Execute(r, paging.Page(r), r.URL.Query().Get("search"))
	if err != nil {
		return web.Fail(err)
	}

	return responses.Paginated(page, whatsappresponse.NewChat)
}
