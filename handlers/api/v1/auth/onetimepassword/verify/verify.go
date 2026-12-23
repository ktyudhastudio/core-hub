package verify

import (
	"errors"

	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	"app/usecases"
	"app/usecases/auth/onetimepassword"
)

type Form struct {
	Whatsapp        string `json:"whatsapp"`
	OneTimePassword string `json:"one_time_password"`

	DeviceName string `json:"device_name"`
	DeviceID   string `json:"device_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Whatsapp, rule.Required, rule.Max(20)),
		rule.Field(&f.OneTimePassword, rule.Required, rule.Size(6)),
	)
}

func Store(r *web.Request) *web.Response {
	var form Form
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "one-time-password-verify:" + form.Whatsapp + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("one_time_password", "Terlalu banyak percobaan masuk. Coba lagi nanti."))
		}

		return web.Fail(err)
	}

	uc := usecases.From(r)

	user, err := uc.Auth.OneTimePassword.Verify.Execute(r, form.Whatsapp, form.OneTimePassword)
	if errors.Is(err, onetimepassword.ErrInvalidCode) {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("one_time_password", "Kode verifikasi salah atau sudah kedaluwarsa.")
	}
	if err != nil {
		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	device := models.AccessToken{Name: optional(form.DeviceName), DeviceID: optional(form.DeviceID)}

	pair, err := uc.Auth.Tokens.Issue.Execute(r, user, device)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(pair)
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
