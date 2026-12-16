// Package whatsapp holds the WhatsApp use cases, one action per file.
package whatsapp

import (
	"go.laravel.com/config"

	"app/utils/integrations/whatsapp"
)

type Usecases struct {
	// Gateway is used by the queued jobs; use cases never call it directly.
	Gateway     whatsapp.Client
	SendMessage SendMessage
	SendMedia   SendMedia
}

func New(env *config.Env) Usecases {
	return Usecases{Gateway: whatsapp.New(env)}
}
