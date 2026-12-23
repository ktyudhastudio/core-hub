package register

import (
	"errors"

	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	userresponse "app/responses/users"
	"app/rules"
	"app/usecases"
)

type Form struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Whatsapp string `json:"whatsapp"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Whatsapp, rule.Required, rules.Whatsapp(nil)),
	)
}

func Store(r *web.Request) *web.Response {
	var form Form
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := rate.Hit(r, "register|"+r.IP(), rate.PerMinute(5)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("whatsapp", "Terlalu banyak pendaftaran. Coba lagi nanti."))
		}

		return web.Fail(err)
	}

	user, err := usecases.From(r).Users.Create.Execute(r, form.Name, form.Email, form.Whatsapp)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Created(userresponse.New(user))
}
