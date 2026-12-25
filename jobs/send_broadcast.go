package jobs

import (
	"context"

	"app/usecases"
)

// SendBroadcast sends one message to a list of recipients; nothing about it is stored.
type SendBroadcast struct {
	BatchID    string
	Recipients []string
	Message    string
}

func (j SendBroadcast) Handle(ctx context.Context) error {
	return usecases.From(ctx).WhatsApp.DeliverBroadcast.Execute(ctx, j.BatchID, j.Recipients, j.Message)
}
