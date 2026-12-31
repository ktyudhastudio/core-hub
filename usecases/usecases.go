package usecases

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	whatsapprepo "app/repositories/whatsapp"
	"app/usecases/access"
	"app/usecases/auth"
	"app/usecases/cloudflarestorage"
	"app/usecases/dashboard"
	"app/usecases/users"
	"app/usecases/whatsapp"
	"app/usecases/whatsappdevices"
)

type Usecases struct {
	Users             users.Usecases
	Access            access.Usecases
	Auth              auth.Usecases
	WhatsApp          whatsapp.Usecases
	WhatsAppDevices   whatsappdevices.Usecases
	CloudflareStorage cloudflarestorage.Usecases
	Dashboard         dashboard.Usecases
}

func New(env *config.Env, app *laravel.App) Usecases {
	baileys := whatsapprepo.NewBaileys(env)

	return Usecases{Users: users.New(), Access: access.New(), Auth: auth.New(env), WhatsApp: whatsapp.New(baileys, time.Duration(env.Int("WHATSAPP_BROADCAST_DELAY_MS", 1000))*time.Millisecond), WhatsAppDevices: whatsappdevices.New(baileys, env.String("WHATSAPP_INTERNAL_TOKEN", "")), Dashboard: dashboard.New(), CloudflareStorage: cloudflarestorage.New(env.String("AWS_BUCKET", ""), env.String("AWS_DIRECTORY", "files"))}
}

func From(ctx context.Context) *Usecases {
	return laravel.ServicesOf[*Usecases](ctx)
}
