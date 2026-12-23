// Package tokens holds the access and refresh token use cases, one action per file.
package tokens

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/config"

	tokenrepo "app/repositories/auth/tokens"
)

type Usecases struct {
	Issue        Issue
	Refresh      Refresh
	Revoke       Revoke
	Authenticate Authenticate
}

func New(env *config.Env) Usecases {
	repo := tokenrepo.New()
	signer := NewSigner(env)
	issue := Issue{
		Repo:            repo,
		Signer:          signer,
		AccessLifetime:  time.Duration(env.Int("AUTH_TOKEN_DAYS", 15)) * 24 * time.Hour,
		RefreshLifetime: time.Duration(env.Int("AUTH_REFRESH_TOKEN_DAYS", 30)) * 24 * time.Hour,
	}

	return Usecases{
		Issue:        issue,
		Refresh:      Refresh{Repo: repo, Issue: issue},
		Revoke:       Revoke{Repo: repo, Signer: signer},
		Authenticate: Authenticate{Repo: repo, Signer: signer},
	}
}

func NewSigner(env *config.Env) Signer {
	return Signer{Secret: []byte(env.String("JWT_SECRET", env.String("APP_KEY", "")))}
}

// Pair is the only moment the tokens exist in plain form; the database keeps hashes.
type Pair struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

func Hash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
