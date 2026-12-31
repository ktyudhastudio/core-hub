package creds

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/service/whatsapp/provider"
	"app/responses"
	"app/usecases"
)

// Creds is the provider's own encoding; null means the device is not linked yet.
type Creds struct {
	Creds *string `json:"creds"`
}

type NewCreds struct {
	Creds string `json:"creds"`
}

func (f *NewCreds) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Creds, rule.Required))
}

func Show(r *web.Request) *web.Response {
	id, err := provider.Device(r)
	if err != nil {
		return web.Fail(err)
	}
	owner, err := provider.Owner(r)
	if err != nil {
		return web.Fail(err)
	}

	creds, err := usecases.From(r).WhatsAppDevices.ReadCreds.Execute(r, id, owner)
	if err != nil {
		return provider.Fail(err)
	}

	return responses.Success(Creds{Creds: creds})
}

func Update(r *web.Request) *web.Response {
	id, err := provider.Device(r)
	if err != nil {
		return web.Fail(err)
	}
	by, err := provider.Writer(r)
	if err != nil {
		return web.Fail(err)
	}

	var form NewCreds
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).WhatsAppDevices.WriteCreds.Execute(r, id, by, form.Creds); err != nil {
		return provider.Fail(err)
	}

	return responses.Success(nil)
}
