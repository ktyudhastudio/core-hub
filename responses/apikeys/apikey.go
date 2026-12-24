// Package apikeys shapes API keys for JSON. The token itself is never part of a key; only Created carries it, once.
package apikeys

import (
	"time"

	"app/models"
)

type APIKey struct {
	ID         int64      `json:"id"`
	Label      *string    `json:"label"`
	Persistent bool       `json:"persistent"`
	ExpiresAt  *time.Time `json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type Created struct {
	APIKey
	Token string `json:"token"`
}

func New(key models.AccessToken) APIKey {
	return APIKey{ID: key.ID, Label: key.Label, Persistent: key.ExpiresAt == nil, ExpiresAt: key.ExpiresAt, LastUsedAt: key.LastUsedAt, CreatedAt: key.CreatedAt, UpdatedAt: key.UpdatedAt}
}

func NewCreated(key models.AccessToken, token string) Created {
	return Created{APIKey: New(key), Token: token}
}
