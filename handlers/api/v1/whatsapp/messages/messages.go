package messages

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/models"
	"app/responses"
	"app/usecases"
)

type NewMessage struct {
	To      string `json:"to"`
	Message string `json:"message"`
}

func (f *NewMessage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.To, rule.Required, rule.Max(64)),
		rule.Field(&f.Message, rule.Required, rule.Max(4096)),
	)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("whatsapp send")); err != nil {
		return web.Fail(err)
	}

	var form NewMessage
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	device, err := provider.Device(r)
	if err != nil {
		return provider.Fail(err)
	}

	if err := usecases.From(r).WhatsApp.SendMessage.Execute(r, device.ID, form.To, form.Message); err != nil {
		return provider.Fail(err)
	}

	return responses.Success(map[string]string{"message": "whatsapp message sent."})
}
