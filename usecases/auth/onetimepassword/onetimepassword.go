// Package onetimepassword holds the one-time login code use cases, one action per file.
package onetimepassword

import (
	"errors"
	"strings"
	"time"

	"go.laravel.com/config"

	onetimepasswordrepo "app/repositories/auth/onetimepassword"
)

// ErrInvalidCode covers an unknown number, a wrong code, an expired code, and one with too many attempts.
var ErrInvalidCode = errors.New("invalid or expired code")

const maxAttempts = 5

type Usecases struct {
	Request Request
	Verify  Verify

	message string
}

func New(env *config.Env) Usecases {
	repo := onetimepasswordrepo.New()
	lifetime := time.Duration(env.Int("AUTH_ONE_TIME_PASSWORD_MINUTES", 5)) * time.Minute

	return Usecases{
		Request: Request{Repo: repo, Lifetime: lifetime},
		Verify:  Verify{Repo: repo},
		message: env.String("AUTH_ONE_TIME_PASSWORD_MESSAGE", "Kode verifikasi Anda: {code}. Berlaku beberapa menit, jangan bagikan kepada siapa pun."),
	}
}

// Message is the WhatsApp text that carries a code.
func (u Usecases) Message(code string) string {
	return strings.ReplaceAll(u.message, "{code}", code)
}
