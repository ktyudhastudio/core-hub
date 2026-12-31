package me

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	userresponse "app/responses/users"
	"app/rules"
	"app/usecases"
)

type Me struct {
	userresponse.User
	Roles        []string `json:"roles"`
	Permissions  []string `json:"permissions"`
	IsSuperAdmin bool     `json:"is_super_admin"`
}

type Profile struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Whatsapp string `json:"whatsapp"`

	user *models.User
}

func (f *Profile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(f.user)),
		rule.Field(&f.Whatsapp, rule.Required, rules.Whatsapp(f.user)),
	)
}

func Show(r *web.Request) *web.Response {
	return respond(r, models.CurrentUser(r))
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form := Profile{user: user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).Users.Update.Execute(r, user, form.Name, form.Email, form.Whatsapp); err != nil {
		return web.Fail(err)
	}

	return respond(r, user)
}

func respond(r *web.Request, user *models.User) *web.Response {

	grants, err := usecases.From(r).Users.Grants.Execute(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(Me{User: userresponse.New(*user), Roles: grants.Roles, Permissions: grants.Permissions, IsSuperAdmin: grants.IsSuperAdmin})
}
