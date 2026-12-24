package users

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	userrepo "app/repositories/user"
	"app/responses"
	userresponse "app/responses/users"
	"app/rules"
	"app/usecases"
	"app/utils/helpers/include"
	"app/utils/helpers/paging"
)

var Resource = routing.Resource{Index: Index, Store: Store, Show: Show, Update: Update, Destroy: Destroy}

type NewUser struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Whatsapp string `json:"whatsapp"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Whatsapp, rule.Required, rules.Whatsapp(nil)),
	)
}

type UserChanges struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Whatsapp string `json:"whatsapp"`

	user *models.User
}

func (f *UserChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(f.user)),
		rule.Field(&f.Whatsapp, rule.Required, rules.Whatsapp(f.user)),
	)
}

var relations = []string{"sessions", "devices", "roles"}

type Filters struct {
	Search   string `json:"search"`
	Verified string `json:"verified"`
	SortBy   string `json:"sort_by"`
	Order    string `json:"order"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100)),
		rule.Field(&f.Verified, rule.In("true", "false")),
		rule.Field(&f.SortBy, rule.In("id", "name", "email", "created_at")),
		rule.Field(&f.Order, rule.In("asc", "desc")),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("users read")); err != nil {
		return web.Fail(err)
	}

	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	loads, err := include.Parse(r.URL.Query().Get("include"), relations...)
	if err != nil {
		return web.Invalid("include", err.Error())
	}

	users, err := usecases.From(r).Users.List.Execute(r, paging.Page(r), userrepo.Filters{
		Search:   filters.Search,
		Verified: filters.Verified,
		SortBy:   filters.SortBy,
		Order:    filters.Order,
		Include:  loads,
	})
	if err != nil {
		return web.Fail(err)
	}

	return responses.Paginated(users, userresponse.New)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("users create")); err != nil {
		return web.Fail(err)
	}

	var form NewUser
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	user, err := usecases.From(r).Users.Create.Execute(r, form.Name, form.Email, form.Whatsapp)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Created(userresponse.New(user))
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("users read")); err != nil {
		return web.Fail(err)
	}

	loads, err := include.Parse(r.URL.Query().Get("include"), relations...)
	if err != nil {
		return web.Invalid("include", err.Error())
	}

	user, err := usecases.From(r).Users.Show.Execute(r, loads)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(userresponse.New(user))
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("users update")); err != nil {
		return web.Fail(err)
	}

	user, err := usecases.From(r).Users.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	form := UserChanges{user: &user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).Users.Update.Execute(r, &user, form.Name, form.Email, form.Whatsapp); err != nil {
		return web.Fail(err)
	}

	return responses.Success(userresponse.New(user))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("users delete")); err != nil {
		return web.Fail(err)
	}

	user, err := usecases.From(r).Users.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).Users.Delete.Execute(r, &user); err != nil {
		return web.Fail(err)
	}

	return responses.Deleted()
}
