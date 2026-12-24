package messages

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/models"
	logrepo "app/repositories/whatsapp/messages"
	"app/responses"
	whatsappresponse "app/responses/whatsapp"
	"app/usecases"
	"app/utils/helpers/paging"
)

var Resource = routing.Resource{Index: Index, Store: Store}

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

	if err := usecases.From(r).WhatsApp.SendMessage.Execute(r, &models.CurrentUser(r).ID, form.To, form.Message); err != nil {
		return provider.Fail(err)
	}

	return responses.Success(map[string]string{"message": "whatsapp message sent."})
}

// Index lists the messages sent through CORE, newest first. Messages sent or received outside CORE are not here.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("whatsapp read")); err != nil {
		return web.Fail(err)
	}

	query := r.URL.Query()
	filter := logrepo.Filter{Search: query.Get("search"), Status: query.Get("status"), To: query.Get("to"), BatchID: query.Get("batch_id")}

	page, err := usecases.From(r).WhatsApp.ListMessages.Execute(r, paging.Page(r), filter)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Paginated(page, whatsappresponse.NewMessage)
}
