package usecases

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	whatsapprepo "app/repositories/whatsapp"
	"app/usecases/cloudflarestorage"
	"app/usecases/users"
	"app/usecases/whatsapp"
)

type Usecases struct {
	Users             users.Usecases
	WhatsApp          whatsapp.Usecases
	CloudflareStorage cloudflarestorage.Usecases
}

func New(env *config.Env, app *laravel.App) Usecases {
	return Usecases{Users: users.New(), WhatsApp: whatsapp.New(whatsapprepo.NewBaileys(env)), CloudflareStorage: cloudflarestorage.New(env.String("AWS_BUCKET", ""), env.String("AWS_DIRECTORY", "files"))}
}

func From(ctx context.Context) *Usecases {
	return laravel.ServicesOf[*Usecases](ctx)
}
