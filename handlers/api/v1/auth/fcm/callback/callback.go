package callback

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	"app/usecases"
	"app/usecases/auth/fcm"
)

type Device struct {
	FCMToken   string `json:"fcm_token"`
	Platform   string `json:"platform"`
	UserAgent  string `json:"user_agent"`
	DeviceID   string `json:"device_id"`
	AppVersion string `json:"app_version"`
}

func (f *Device) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FCMToken, rule.Required),
		rule.Field(&f.Platform, rule.Required, rule.In("android", "ios")),
		rule.Field(&f.UserAgent, rule.Required),
		rule.Field(&f.DeviceID, rule.Required),
		rule.Field(&f.AppVersion, rule.Max(50)),
	)
}

func Store(r *web.Request) *web.Response {
	var form Device
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	token, err := usecases.From(r).Auth.FCM.Callback.Execute(r, models.CurrentUser(r).ID, fcm.Device{FCMToken: form.FCMToken, DeviceID: form.DeviceID, Platform: form.Platform, UserAgent: form.UserAgent, AppVersion: form.AppVersion})
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(token)
}
