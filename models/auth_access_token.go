package models

import "time"

type AccessToken struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Name      *string    `json:"name"`
	DeviceID  *string    `json:"device_id"`
	Token     string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (AccessToken) TableName() string {
	return "auth_access_tokens"
}
