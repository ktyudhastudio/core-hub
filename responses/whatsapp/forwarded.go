package whatsapp

import (
	"encoding/json"

	"go.laravel.com/web"

	"app/usecases/whatsapp"
)

// Forwarded answers with the provider's data unchanged in the standard envelope; its other top-level fields stay siblings.
func Forwarded(reply whatsapp.Reply) *web.Response {
	body := make(map[string]json.RawMessage, len(reply.Extra)+2)
	for key, value := range reply.Extra {
		body[key] = value
	}

	body["status"] = json.RawMessage(`"success"`)
	body["data"] = json.RawMessage("null")
	if len(reply.Data) > 0 {
		body["data"] = reply.Data
	}

	return web.JSON(body)
}
