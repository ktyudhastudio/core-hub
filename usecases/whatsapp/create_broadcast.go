package whatsapp

import (
	"context"

	"go.laravel.com/str"

	"app/models"
	logrepo "app/repositories/whatsapp/messages"
)

type CreateBroadcast struct{ Log logrepo.Repository }

// Execute logs one pending message per recipient under a new batch id; DeliverBroadcast sends them later.
func (u CreateBroadcast) Execute(ctx context.Context, userID int64, recipients []string, text string) (string, error) {
	batchID := str.UUID()

	rows := make([]models.WhatsAppMessage, len(recipients))
	for i, to := range recipients {
		rows[i] = models.WhatsAppMessage{UserID: &userID, To: to, Kind: models.MessageText, Body: &text, Status: models.MessagePending, BatchID: &batchID}
	}

	return batchID, u.Log.CreateMany(ctx, rows)
}
