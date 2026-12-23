// Package access holds the role and permission use cases.
package access

import (
	"app/models"
	accessrepo "app/repositories/access"
	"app/usecases/crud"
)

type Usecases struct {
	Roles           crud.Set[models.Role]
	Permissions     crud.Set[models.Permission]
	SyncPermissions SyncRolePermissions
	SyncRoles       SyncUserRoles
}

func New() Usecases {
	return Usecases{
		Roles:           crud.NewSet(accessrepo.NewRoles()),
		Permissions:     crud.NewSet(accessrepo.NewPermissions()),
		SyncPermissions: SyncRolePermissions{},
		SyncRoles:       SyncUserRoles{},
	}
}
