package devices

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/models"
	"app/responses"
	deviceresponse "app/responses/whatsappdevices"
	"app/usecases"
	"app/usecases/whatsappdevices"
	"app/utils/helpers/paging"
)

var Resource = routing.Resource{Index: Index, Store: Store, Show: Show, Update: Update, Destroy: Destroy}

var (
	read   = models.HasPermission("whatsapp-devices read")
	manage = models.HasPermission("whatsapp-devices manage")
)

type NewDevice struct {
	Name      string `json:"name"`
	IsDefault bool   `json:"is_default"`
}

func (f *NewDevice) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

// DeviceChanges can make a device the default but not unset it: another device takes the default over instead.
type DeviceChanges struct {
	Name      validation.Sometimes[string] `json:"name"`
	Enabled   validation.Sometimes[bool]   `json:"enabled"`
	IsDefault bool                         `json:"is_default"`
}

func (f *DeviceChanges) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, read); err != nil {
		return web.Fail(err)
	}

	devices, err := usecases.From(r).WhatsAppDevices.List.Execute(r, paging.Page(r))
	if err != nil {
		return web.Fail(err)
	}

	return responses.Paginated(devices, deviceresponse.New)
}

// Store adds a device; its QR code then appears under the device's /connection.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	var form NewDevice
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	device := models.WhatsAppDevice{Name: form.Name, IsDefault: form.IsDefault, Enabled: true}
	if err := usecases.From(r).WhatsAppDevices.Create.Execute(r, &device); err != nil {
		return web.Fail(err)
	}

	return responses.Created(deviceresponse.New(device))
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, read); err != nil {
		return web.Fail(err)
	}

	device, err := usecases.From(r).WhatsAppDevices.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(deviceresponse.New(device))
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	device, err := usecases.From(r).WhatsAppDevices.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	var form DeviceChanges
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	changes := whatsappdevices.Changes{MakeDefault: form.IsDefault}
	if name, sent := form.Name.Get(); sent {
		changes.Name = &name
	}
	if enabled, sent := form.Enabled.Get(); sent {
		changes.Enabled = &enabled
	}

	device, err = usecases.From(r).WhatsAppDevices.Update.Execute(r, device, changes)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(deviceresponse.New(device))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	device, err := usecases.From(r).WhatsAppDevices.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).WhatsAppDevices.Delete.Execute(r, &device); err != nil {
		return provider.Fail(err)
	}

	return responses.Deleted()
}
