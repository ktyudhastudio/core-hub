package logout

import (
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	"app/usecases"
)

type Logout struct {
	DeviceID string `json:"device_id"`
}

func Destroy(r *web.Request) *web.Response {
	var form Logout
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).Auth.Tokens.Revoke.Execute(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	if form.DeviceID != "" {
		if err := usecases.From(r).Auth.FCM.Deactivate.Execute(r, models.CurrentUser(r).ID, form.DeviceID); err != nil {
			return web.Fail(err)
		}
	}

	return responses.Success(nil)
}
