package tokens

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Repository struct{}

func New() Repository {
	return Repository{}
}

func (Repository) CreatePair(ctx context.Context, access *models.AccessToken, refresh *models.RefreshToken) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, access); err != nil {
			return err
		}

		refresh.AccessTokenID = access.ID

		return model.Create(ctx, refresh)
	})
}

func (Repository) FindByHash(ctx context.Context, hash string) (models.AccessToken, error) {
	return model.Query[models.AccessToken]().Where("token", "=", hash).First(ctx)
}

func (Repository) FindActive(ctx context.Context, hash string, now time.Time) (models.AccessToken, error) {
	return model.Query[models.AccessToken]().
		Where("token", "=", hash).
		WhereNull("revoked_at").
		WhereGroup(func(q *model.Builder[models.AccessToken]) *model.Builder[models.AccessToken] {
			return q.WhereNull("expires_at").OrWhere("expires_at", ">", now)
		}).
		First(ctx)
}

func (Repository) FindUser(ctx context.Context, id int64) (models.User, error) {
	return model.Query[models.User]().Find(ctx, id)
}

func (Repository) FindActiveRefresh(ctx context.Context, hash string, now time.Time) (models.RefreshToken, error) {
	return model.Query[models.RefreshToken]().
		Where("token", "=", hash).
		WhereNull("revoked_at").
		Where("expires_at", ">", now).
		First(ctx)
}

func (Repository) FindAccess(ctx context.Context, id int64) (models.AccessToken, error) {
	return model.Query[models.AccessToken]().Find(ctx, id)
}

func (Repository) Revoke(ctx context.Context, accessTokenID int64, now time.Time) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.RefreshToken]().
			Where("access_token_id", "=", accessTokenID).
			WhereNull("revoked_at").
			Update(ctx, db.Values{"revoked_at": now}); err != nil {
			return err
		}

		_, err := model.Query[models.AccessToken]().
			Where("id", "=", accessTokenID).
			WhereNull("revoked_at").
			Update(ctx, db.Values{"revoked_at": now})

		return err
	})
}

func (Repository) Touch(ctx context.Context, access *models.AccessToken, now time.Time) error {
	return model.Update(ctx, access, db.Values{"last_used_at": now})
}
