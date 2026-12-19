package status

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/responses"
	"app/usecases"
)

var Resource = routing.Resource{Index: Index}

func Index(r *web.Request) *web.Response {
	status, err := usecases.From(r).WhatsApp.Status.Execute(r)
	if err != nil {
		return provider.Fail(err)
	}

	return responses.Success(map[string]bool{"connected": status.Connected})
}
