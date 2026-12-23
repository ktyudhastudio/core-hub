package refresh

import (
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/responses"
	"app/usecases"
)

type Request struct {
	RefreshToken string `json:"refresh_token"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.RefreshToken, rule.Required))
}

func Store(r *web.Request) *web.Response {
	var form Request
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	pair, err := usecases.From(r).Auth.Tokens.Refresh.Execute(r, form.RefreshToken)
	if db.IsNotFound(err) {
		return web.Abort(401)
	}
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(pair)
}
