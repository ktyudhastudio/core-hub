package users

import (
	"time"

	"app/models"
	"app/responses"
	roleresponse "app/responses/roles"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Whatsapp        *string    `json:"whatsapp"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Sessions []Session           `json:"sessions,omitzero"`
	Devices  []Device            `json:"devices,omitzero"`
	Roles    []roleresponse.Role `json:"roles,omitzero"`
}

type Session struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Label     *string    `json:"label"`
	DeviceID  *string    `json:"device_id"`
	ExpiresAt *time.Time `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type Device struct {
	ID         int64      `json:"id"`
	DeviceID   string     `json:"device_id"`
	Platform   *string    `json:"platform"`
	AppVersion *string    `json:"app_version"`
	Status     string     `json:"status"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

func New(user models.User) User {
	return User{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		Whatsapp:        user.Whatsapp,
		EmailVerifiedAt: user.EmailVerifiedAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
		Sessions:        loaded(user.Sessions, session),
		Devices:         loaded(user.Devices, device),
		Roles:           loaded(user.Roles, roleresponse.New),
	}
}

// loaded keeps an unloaded relation nil, so the response leaves it out, and an empty loaded one as [].
func loaded[T, R any](items []T, resource func(T) R) []R {
	if items == nil {
		return nil
	}

	return responses.Collection(items, resource)
}

func session(token models.AccessToken) Session {
	return Session{ID: token.ID, Name: token.Name, Label: token.Label, DeviceID: token.DeviceID, ExpiresAt: token.ExpiresAt, RevokedAt: token.RevokedAt, CreatedAt: token.CreatedAt}
}

func device(token models.FCMToken) Device {
	return Device{ID: token.ID, DeviceID: token.DeviceID, Platform: token.Platform, AppVersion: token.AppVersion, Status: token.Status, LastUsedAt: token.LastUsedAt}
}
