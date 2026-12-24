package whatsapp

import (
	"context"

	"app/models"
	logrepo "app/repositories/whatsapp/messages"
)

type SendMedia struct {
	Repo Repository
	Log  logrepo.Repository
}

func (u SendMedia) Execute(ctx context.Context, userID *int64, media Media) error {
	err := u.Repo.SendMedia(ctx, media)

	return record(ctx, u.Log, models.WhatsAppMessage{
		UserID: userID, To: media.To, Kind: models.MessageMedia, Body: optional(media.Caption), FileName: &media.Name,
	}, err)
}
