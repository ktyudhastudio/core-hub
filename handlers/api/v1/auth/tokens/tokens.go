package tokens

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/usecases"
	"app/usecases/auth/tokens"
)

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	user, err := usecases.From(r).Auth.Tokens.Authenticate.Execute(r, token)
	if errors.Is(err, tokens.ErrInvalidToken) {
		return nil, nil
	}

	return auth.Found(&user, err)
}
