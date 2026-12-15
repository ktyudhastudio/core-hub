package users

import (
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	userresponse "app/responses/users"
	"app/usecases"
)

var Resource = routing.Resource{Index: Index, Store: Store, Show: Show, Update: Update, Destroy: Destroy}

type NewUser struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

/** password kosong = password lama dipertahankan */
type UserChanges struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`

	user *models.User
}

func (f *UserChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(f.user)),
		rule.Field(&f.Password, rule.Min(8), hash.Password),
	)
}

func Index(r *web.Request) *web.Response {
	users, err := usecases.From(r).Users.List.Execute(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return responses.Paginated(users, userresponse.New)
}

func Store(r *web.Request) *web.Response {
	var form NewUser
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	user, err := usecases.From(r).Users.Create.Execute(r, form.Name, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Created(userresponse.New(user))
}

func Show(r *web.Request) *web.Response {
	user, err := usecases.From(r).Users.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(userresponse.New(user))
}

func Update(r *web.Request) *web.Response {
	user, err := usecases.From(r).Users.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	form := UserChanges{user: &user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).Users.Update.Execute(r, &user, form.Name, form.Email, form.Password); err != nil {
		return web.Fail(err)
	}

	return responses.Success(userresponse.New(user))
}

func Destroy(r *web.Request) *web.Response {
	user, err := usecases.From(r).Users.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).Users.Delete.Execute(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
