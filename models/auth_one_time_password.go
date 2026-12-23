package models

import "time"

// OneTimePassword is one WhatsApp login code. A user may hold several at once, so each device can log in with its own.
type OneTimePassword struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Code      string     `json:"-"`
	Attempts  int        `json:"attempts"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (OneTimePassword) TableName() string {
	return "auth_one_time_passwords"
}
