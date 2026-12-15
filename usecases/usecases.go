package usecases

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/usecases/users"
)

type Usecases struct {
	Users users.Usecases
}

func New(env *config.Env, app *laravel.App) Usecases {
	return Usecases{Users: users.New()}
}

func From(ctx context.Context) *Usecases {
	return laravel.ServicesOf[*Usecases](ctx)
}
