// Package auth groups the authentication use cases: onetimepassword/, tokens/, apikeys/ and fcm/.
package auth

import (
	"go.laravel.com/config"

	"app/usecases/auth/apikeys"
	"app/usecases/auth/fcm"
	"app/usecases/auth/onetimepassword"
	"app/usecases/auth/tokens"
)

type Usecases struct {
	APIKeys         apikeys.Usecases
	OneTimePassword onetimepassword.Usecases
	Tokens          tokens.Usecases
	FCM             fcm.Usecases
}

func New(env *config.Env) Usecases {
	return Usecases{
		APIKeys:         apikeys.New(env),
		OneTimePassword: onetimepassword.New(env),
		Tokens:          tokens.New(env),
		FCM:             fcm.New(),
	}
}
