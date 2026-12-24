package roles

import (
	"time"

	"app/models"
	"app/responses"
)

type Role struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Permissions []Permission `json:"permissions,omitzero"`
}

type Permission struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func New(role models.Role) Role {
	out := Role{ID: role.ID, Name: role.Name, CreatedAt: role.CreatedAt, UpdatedAt: role.UpdatedAt}
	if role.Permissions != nil {
		out.Permissions = responses.Collection(role.Permissions, NewPermission)
	}

	return out
}

func NewPermission(permission models.Permission) Permission {
	return Permission{ID: permission.ID, Name: permission.Name, CreatedAt: permission.CreatedAt, UpdatedAt: permission.UpdatedAt}
}
