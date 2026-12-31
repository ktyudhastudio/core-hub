package media

import (
	"io"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/models"
	"app/responses"
	"app/usecases"
	"app/usecases/whatsapp"
)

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

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("whatsapp send")); err != nil {
		return web.Fail(err)
	}

	var form NewMedia
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	device, err := provider.Device(r)
	if err != nil {
		return provider.Fail(err)
	}

	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return web.Fail(err)
	}

	media := whatsapp.Media{Device: device.ID, To: form.To, Name: form.File.Name, Data: data, Caption: form.Caption}
	if err := usecases.From(r).WhatsApp.SendMedia.Execute(r, media); err != nil {
		return provider.Fail(err)
	}

	return responses.Success(map[string]string{"message": "whatsapp media sent."})
}
