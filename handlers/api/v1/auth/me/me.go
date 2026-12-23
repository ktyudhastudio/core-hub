package me

import (
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	userresponse "app/responses/users"
)

func Show(r *web.Request) *web.Response {
	return responses.Success(userresponse.New(*models.CurrentUser(r)))
}
