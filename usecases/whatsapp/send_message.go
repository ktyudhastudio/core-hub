package whatsapp

import "context"

type SendMessage struct{ Repo Repository }

func (u SendMessage) Execute(ctx context.Context, to, text string) error {
	return u.Repo.SendText(ctx, to, text)
}
