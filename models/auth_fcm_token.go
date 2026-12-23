package models

import "time"

const (
	FCMActive   = "active"
	FCMInactive = "inactive"
)

type FCMToken struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	UserAgent  *string    `json:"user_agent"`
	FCMToken   string     `json:"fcm_token" db:"fcm_token"`
	DeviceID   string     `json:"device_id"`
	Platform   *string    `json:"platform"`
	AppVersion *string    `json:"app_version"`
	Status     string     `json:"status"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (FCMToken) TableName() string {
	return "auth_fcm_tokens"
}
