package models

import "time"

type RefreshToken struct {
	ID            int64      `json:"id"`
	AccessTokenID int64      `json:"access_token_id"`
	Token         string     `json:"-"`
	ExpiresAt     time.Time  `json:"expires_at"`
	RevokedAt     *time.Time `json:"revoked_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (RefreshToken) TableName() string {
	return "auth_refresh_tokens"
}
