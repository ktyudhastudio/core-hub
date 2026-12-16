package media

import (
	"go.laravel.com/routing"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/responses"
	"app/usecases"
)

var Resource = routing.Resource{Store: Store}

type NewMedia struct {
	To      string      `json:"to"`
	Caption string      `json:"caption"`
	File    *web.Upload `json:"file"`
}

func (f *NewMedia) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.To, rule.Required, rule.Max(64)),
		rule.Field(&f.Caption, rule.Max(1024)),
		rule.Field(&f.File, rule.Required, rule.Max(16384)),
	)
}

// Store keeps the file and queues it; delivery and retries happen in the whatsapp queue worker.
func Store(r *web.Request) *web.Response {
	var form NewMedia
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	path, err := form.File.Store(r, storage.From(r), "whatsapp")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := usecases.From(r).WhatsApp.SendMedia.Execute(r, form.To, path, form.Caption); err != nil {
		_ = storage.Delete(r, path)
		return web.Fail(err)
	}

	return responses.Accepted("whatsapp media is being sent.")
}
