package messages

import (
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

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

// Store queues the message; delivery and retries happen in the whatsapp queue worker.
func Store(r *web.Request) *web.Response {
	var form NewMessage
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	_, err := usecases.From(r).WhatsApp.SendMessage.Execute(r, form.To, form.Message)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Accepted("whatsapp message is being sent.")
}
