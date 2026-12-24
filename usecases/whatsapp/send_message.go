package whatsapp

import (
	"context"

	"app/models"
	logrepo "app/repositories/whatsapp/messages"
)

type SendMessage struct {
	Repo Repository
	Log  logrepo.Repository
}

func (u SendMessage) Execute(ctx context.Context, userID *int64, to, text string) error {
	err := u.Repo.SendText(ctx, to, text)

	return record(ctx, u.Log, models.WhatsAppMessage{UserID: userID, To: to, Kind: models.MessageText, Body: &text}, err)
}
