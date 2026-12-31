package keys

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/service/whatsapp/provider"
	repo "app/repositories/whatsappdevices"
	"app/responses"
	"app/usecases"
)

type Lookup struct {
	Type string   `json:"type"`
	IDs  []string `json:"ids"`
}

func (f *Lookup) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Type, rule.Required, rule.Max(100)))
}

// Changes are grouped by key type: Set maps key ids to values, Delete lists key ids.
type Changes struct {
	Set    map[string]map[string]string `json:"set"`
	Delete map[string][]string          `json:"delete"`
}

// Show reads keys. It is a POST because one read may name hundreds of ids.
func Show(r *web.Request) *web.Response {
	id, err := provider.Device(r)
	if err != nil {
		return web.Fail(err)
	}
	owner, err := provider.Owner(r)
	if err != nil {
		return web.Fail(err)
	}

	var form Lookup
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	values, err := usecases.From(r).WhatsAppDevices.ReadKeys.Execute(r, id, owner, form.Type, form.IDs)
	if err != nil {
		return provider.Fail(err)
	}

	return responses.Success(values)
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

	changes, err := r.JSON[Changes]()
	if err != nil {
		return web.Fail(err)
	}

	var set []repo.AuthKey
	for kind, values := range changes.Set {
		for key, value := range values {
			set = append(set, repo.AuthKey{Type: kind, ID: key, Value: value})
		}
	}

	if err := usecases.From(r).WhatsAppDevices.WriteKeys.Execute(r, id, by, set, changes.Delete); err != nil {
		return provider.Fail(err)
	}

	return responses.Success(nil)
}
