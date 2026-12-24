package whatsapp

import (
	"context"

	"app/models"
	logrepo "app/repositories/whatsapp/messages"
)

type ShowBroadcast struct{ Log logrepo.Repository }

// Execute reads a batch back from the log; an unknown batch id gives no rows.
func (u ShowBroadcast) Execute(ctx context.Context, batchID string) ([]models.WhatsAppMessage, error) {
	return u.Log.Batch(ctx, batchID)
}
