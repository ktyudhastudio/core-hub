// Package gateway passes WhatsApp provider features through to the provider unchanged,
// after the route's permission check. Nothing is stored.
package gateway

import (
	"io"
	"net/url"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/models"
	whatsappresponse "app/responses/whatsapp"
	"app/usecases"
	"app/usecases/whatsapp"
)

// Forward guards the route with permission, then sends the call to the provider's path.
// "{name}" in path is filled with the escaped route value of the same name.
func Forward(method, path, permission string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		if err := auth.Authorize(r, models.HasPermission(permission)); err != nil {
			return web.Fail(err)
		}

		device, err := provider.Device(r)
		if err != nil {
			return provider.Fail(err)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			return web.Fail(err)
		}

		reply, err := usecases.From(r).WhatsApp.Forward.Execute(r, whatsapp.Request{
			Device:      device.ID,
			Method:      method,
			Path:        fill(path, r),
			Query:       r.URL.Query(),
			Body:        body,
			ContentType: r.Header.Get("Content-Type"),
		})
		if err != nil {
			return provider.Fail(err)
		}

		return whatsappresponse.Forwarded(reply)
	}
}

func fill(path string, r *web.Request) string {
	for {
		start := strings.IndexByte(path, '{')
		end := strings.IndexByte(path, '}')
		if start < 0 || end < start {
			return path
		}

		path = path[:start] + url.PathEscape(r.PathValue(path[start+1:end])) + path[end+1:]
	}
}
