package whatsapp

import (
	"context"
	"uuid"
)

type SendMessage struct{ Repo Repository }

func (u SendMessage) Execute(ctx context.Context, device uuid.UUID, to, text string) error {
	return u.Repo.SendText(ctx, device, to, text)
}
