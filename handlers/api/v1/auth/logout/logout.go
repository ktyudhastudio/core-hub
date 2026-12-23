package logout

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	if err := model.Update(r, models.CurrentUser(r), db.Values{"api_token": nil}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
