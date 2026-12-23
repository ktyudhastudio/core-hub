package tokens

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid token")

type Signer struct {
	Secret []byte
}

// Sign makes the JWT the client holds; its jti is the key of the row that can revoke it.
// A zero expiresAt signs a token without exp; only the database row can end it.
func (s Signer) Sign(jti string, userID string, expiresAt time.Time) (string, error) {
	claims := jwt.RegisteredClaims{ID: jti, Subject: userID, IssuedAt: jwt.NewNumericDate(time.Now())}
	if !expiresAt.IsZero() {
		claims.ExpiresAt = jwt.NewNumericDate(expiresAt)
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.Secret)
}

func (s Signer) Parse(token string) (jti string, err error) {
	var claims jwt.RegisteredClaims

	parsed, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return s.Secret, nil },
		jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !parsed.Valid || claims.ID == "" {
		return "", ErrInvalidToken
	}

	return claims.ID, nil
}
