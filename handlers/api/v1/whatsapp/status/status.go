package status

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/models"
	"app/responses"
	"app/usecases"
)

var Resource = routing.Resource{Index: Index}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("whatsapp status")); err != nil {
		return web.Fail(err)
	}

	status, err := usecases.From(r).WhatsApp.Status.Execute(r)
	if err != nil {
		return provider.Fail(err)
	}

	return responses.Success(map[string]bool{"connected": status.Connected})
}
