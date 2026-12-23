// Package apikeys holds the API key use cases, one action per file.
// A key is an access token named models.APIKey: an opaque random secret the user creates, lists, renames and revokes.
package apikeys

import (
	"time"

	"go.laravel.com/config"

	keyrepo "app/repositories/auth/apikeys"
)

type Usecases struct {
	Create Create
	List   List
	Find   Find
	Rename Rename
	Revoke Revoke
}

func New(env *config.Env) Usecases {
	repo := keyrepo.New()
	lifetime := time.Duration(env.Int("AUTH_API_KEY_DAYS", 365)) * 24 * time.Hour

	return Usecases{
		Create: Create{Repo: repo, Lifetime: lifetime},
		List:   List{Repo: repo},
		Find:   Find{Repo: repo},
		Rename: Rename{Repo: repo},
		Revoke: Revoke{Repo: repo},
	}
}
