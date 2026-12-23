package apikeys

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

type Repository struct{}

func New() Repository {
	return Repository{}
}

func (Repository) Create(ctx context.Context, key *models.AccessToken) error {
	return model.Create(ctx, key)
}

// owned scopes every query to the user's live keys, so a key of someone else reads as missing.
func owned(userID int64) *model.Builder[models.AccessToken] {
	return model.Query[models.AccessToken]().
		Where("user_id", "=", userID).
		Where("name", "=", models.APIKey).
		WhereNull("revoked_at")
}

func (Repository) Paginate(ctx context.Context, userID int64, page pagination.Page) (*pagination.Paginator[models.AccessToken], error) {
	return owned(userID).OrderByDesc("id").Paginate(ctx, page)
}

func (Repository) Find(ctx context.Context, userID, id int64) (models.AccessToken, error) {
	return owned(userID).Where("id", "=", id).First(ctx)
}

func (Repository) SetLabel(ctx context.Context, key *models.AccessToken, label string) error {
	return model.Update(ctx, key, db.Values{"label": label})
}

func (Repository) Revoke(ctx context.Context, key *models.AccessToken, now time.Time) error {
	return model.Update(ctx, key, db.Values{"revoked_at": now})
}
