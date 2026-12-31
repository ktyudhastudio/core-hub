package dashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	dashboardresponse "app/responses/dashboard"
	"app/usecases"
)

var Resource = routing.Resource{Index: Index}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("dashboard read")); err != nil {
		return web.Fail(err)
	}

	uc := usecases.From(r)

	result, err := uc.Dashboard.Summary.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	// No default device, or a provider that is down, must not break the dashboard, so connected is then null.
	var connected *bool
	if device, err := uc.WhatsAppDevices.Default.Execute(r); err == nil {
		if status, err := uc.WhatsApp.Status.Execute(r, device.ID); err == nil {
			connected = &status.Connected
		}
	}

	return responses.Success(dashboardresponse.New(result, connected))
}
