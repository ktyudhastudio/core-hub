package whatsapp

import "context"

type ListChats struct{ Repo Repository }

func (u ListChats) Execute(ctx context.Context, search string, page, limit int) (Chats, error) {
	return u.Repo.ListChats(ctx, search, page, limit)
}
