// Package auth groups the authentication use cases: onetimepassword/, tokens/ and fcm/.
package auth

import (
	"go.laravel.com/config"

	"app/usecases/auth/fcm"
	"app/usecases/auth/onetimepassword"
	"app/usecases/auth/tokens"
)

type Usecases struct {
	OneTimePassword onetimepassword.Usecases
	Tokens          tokens.Usecases
	FCM             fcm.Usecases
}

func New(env *config.Env) Usecases {
	return Usecases{OneTimePassword: onetimepassword.New(env), Tokens: tokens.New(env), FCM: fcm.New()}
}
