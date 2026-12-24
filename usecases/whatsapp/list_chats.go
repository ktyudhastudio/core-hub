package whatsapp

import (
	"context"

	"go.laravel.com/pagination"

	logrepo "app/repositories/whatsapp/messages"
)

type ListChats struct{ Log logrepo.Repository }

func (u ListChats) Execute(ctx context.Context, page pagination.Page, search string) (*pagination.Paginator[logrepo.Chat], error) {
	return u.Log.Chats(ctx, page, search)
}
