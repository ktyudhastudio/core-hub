package tokens

import (
	"errors"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/usecases"
	"app/usecases/auth/tokens"
)

// User lets in only a login, never an API key, so a key can't manage accounts or mint more keys.
func User(r *web.Request) (*models.User, error) {
	return guard(r, models.UserAccessToken)
}

// UserOrKey lets in a login or an API key.
func UserOrKey(r *web.Request) (*models.User, error) {
	return guard(r, models.UserAccessToken, models.APIKey)
}

func guard(r *web.Request, names ...string) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	user, name, err := usecases.From(r).Auth.Tokens.Authenticate.Execute(r, token)
	if errors.Is(err, tokens.ErrInvalidToken) {
		return nil, nil
	}

	found, err := auth.Found(&user, err)
	if found == nil || err != nil || !slices.Contains(names, name) {
		return nil, err
	}

	return found, nil
}
