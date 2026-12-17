package usecases

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/usecases/cloudflarestorage"
	"app/usecases/users"
	"app/usecases/whatsapp"
	whatsappclient "app/utils/integrations/whatsapp"
)

type Usecases struct {
	Users             users.Usecases
	WhatsApp          whatsapp.Usecases
	CloudflareStorage cloudflarestorage.Usecases
}

func New(env *config.Env, app *laravel.App) Usecases {
	return Usecases{Users: users.New(), WhatsApp: whatsapp.New(env), CloudflareStorage: cloudflarestorage.New(env.String("AWS_BUCKET", ""), env.String("AWS_DIRECTORY", "files"))}
}

func From(ctx context.Context) *Usecases {
	return laravel.ServicesOf[*Usecases](ctx)
}

// WhatsAppGateway lets queued jobs reach the gateway without importing this package.
func (u *Usecases) WhatsAppGateway() whatsappclient.Client { return u.WhatsApp.Gateway }
