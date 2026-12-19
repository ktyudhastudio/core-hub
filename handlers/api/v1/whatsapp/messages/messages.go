package messages

import (
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/responses"
	"app/usecases"
)

var Resource = routing.Resource{Store: Store}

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
	var form NewMessage
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).WhatsApp.SendMessage.Execute(r, form.To, form.Message); err != nil {
		return provider.Fail(err)
	}

	return responses.Success(map[string]string{"message": "whatsapp message sent."})
}
