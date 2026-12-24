package me

import (
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	userresponse "app/responses/users"
	"app/usecases"
)

type Me struct {
	userresponse.User
	Roles        []string `json:"roles"`
	Permissions  []string `json:"permissions"`
	IsSuperAdmin bool     `json:"is_super_admin"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	grants, err := usecases.From(r).Users.Grants.Execute(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(Me{User: userresponse.New(*user), Roles: grants.Roles, Permissions: grants.Permissions, IsSuperAdmin: grants.IsSuperAdmin})
}
