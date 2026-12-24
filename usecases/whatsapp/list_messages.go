package whatsapp

import (
	"context"

	"go.laravel.com/pagination"

	"app/models"
	logrepo "app/repositories/whatsapp/messages"
)

type ListMessages struct{ Log logrepo.Repository }

func (u ListMessages) Execute(ctx context.Context, page pagination.Page, filter logrepo.Filter) (*pagination.Paginator[models.WhatsAppMessage], error) {
	return u.Log.Paginate(ctx, page, filter)
}
