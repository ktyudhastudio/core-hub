package user

import (
	"context"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
	"app/repositories/crud"
)

type Users struct {
	crud.Repository[models.User]
}

func NewUsers() Users {
	return Users{crud.Repository[models.User]{RouteParam: "user"}}
}

// Filters narrows and orders the user list. Empty fields leave it alone.
type Filters struct {
	Search   string
	Verified string
	SortBy   string
	Order    string
	Include  []string
}

var sortable = map[string]string{"id": "id", "name": "name", "email": "email", "created_at": "created_at"}

func (Users) Search(ctx context.Context, page pagination.Page, filters Filters) (*pagination.Paginator[models.User], error) {
	query := model.Query[models.User]().With(filters.Include...)

	if filters.Search != "" {
		pattern := "%" + likeEscaper.Replace(filters.Search) + "%"

		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("whatsapp", pattern, false)
		})
	}

	switch filters.Verified {
	case "true":
		query = query.WhereNotNull("email_verified_at")
	case "false":
		query = query.WhereNull("email_verified_at")
	}

	column, ok := sortable[filters.SortBy]
	if !ok {
		column = "id"
	}

	if filters.Order == "desc" {
		query = query.OrderByDesc(column)
	} else {
		query = query.OrderBy(column)
	}
	if column != "id" {
		query = query.OrderBy("id")
	}

	return query.Paginate(ctx, page)
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (Users) FindWith(r model.Request, relations []string) (models.User, error) {
	return model.Query[models.User]().With(relations...).FromRoute(r, "user")
}
