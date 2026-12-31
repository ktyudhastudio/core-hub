package request

import (
	"errors"

	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/responses"
	"app/usecases"
)

type Form struct {
	Whatsapp string `json:"whatsapp"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Whatsapp, rule.Required, rule.Max(20)))
}

func Store(r *web.Request) *web.Response {
	var form Form
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(4)
	key := "one-time-password-request:" + form.Whatsapp + "|" + r.IP()

	if err := rate.Hit(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("whatsapp", "Terlalu banyak permintaan kode. Coba lagi nanti."))
		}

		return web.Fail(err)
	}

	uc := usecases.From(r)

	code, to, err := uc.Auth.OneTimePassword.Request.Execute(r, form.Whatsapp)
	if err != nil {
		return web.Fail(err)
	}

	if code != "" {
		device, err := uc.WhatsAppDevices.Default.Execute(r)
		if err != nil {
			return provider.Fail(err)
		}

		if err := uc.WhatsApp.SendMessage.Execute(r, device.ID, to, uc.Auth.OneTimePassword.Message(code)); err != nil {
			return provider.Fail(err)
		}
	}

	return responses.Success(map[string]string{"message": "please check your whatsapp for the verification code."})
}
