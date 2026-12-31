package status

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/service/whatsapp/provider"
	"app/models"
	"app/responses"
	"app/usecases"
)

type Report struct {
	Status string  `json:"status"`
	JID    *string `json:"jid"`
}

func (f *Report) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.DeviceConnecting, models.DeviceOpen, models.DeviceClosed, models.DeviceLoggedOut)),
		rule.Field(&f.JID, rule.Max(255)),
	)
}

func Update(r *web.Request) *web.Response {
	id, err := provider.Device(r)
	if err != nil {
		return web.Fail(err)
	}
	by, err := provider.Writer(r)
	if err != nil {
		return web.Fail(err)
	}

	var form Report
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).WhatsAppDevices.ReportStatus.Execute(r, id, by, form.Status, form.JID); err != nil {
		return provider.Fail(err)
	}

	return responses.Success(nil)
}
