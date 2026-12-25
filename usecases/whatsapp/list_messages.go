package whatsapp

import "context"

type ListMessages struct{ Repo Repository }

func (u ListMessages) Execute(ctx context.Context, jid string, limit int, before string) (ChatMessages, error) {
	return u.Repo.ListMessages(ctx, jid, limit, before)
}
