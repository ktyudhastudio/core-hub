package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Whatsapp        *string    `json:"whatsapp"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Sessions []AccessToken `json:"sessions,omitzero" model:"has_many"`
	Devices  []FCMToken    `json:"devices,omitzero" model:"has_many"`
	Roles    []Role        `json:"roles,omitzero" model:"belongs_to_many,table=user_has_roles"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

// Users log in with a one-time password, so there is no password to check.
func (u User) AuthPassword() string {
	return ""
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
