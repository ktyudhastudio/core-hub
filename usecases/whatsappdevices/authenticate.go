package whatsappdevices

import (
	"crypto/subtle"
	"errors"
)

var (
	ErrInternalAPIDisabled = errors.New("the internal whatsapp API is disabled")
	ErrInvalidToken        = errors.New("invalid token")
)

// Authenticate checks the shared token of the provider service, which may read and write every device's login.
type Authenticate struct{ Token string }

func (a Authenticate) Execute(token string) error {
	if a.Token == "" {
		return ErrInternalAPIDisabled
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(a.Token)) != 1 {
		return ErrInvalidToken
	}

	return nil
}
