package jobs

import (
	"context"
	"uuid"

	"app/usecases"
)

// SendBroadcast sends one message to a list of recipients; nothing about it is stored.
type SendBroadcast struct {
	DeviceID   uuid.UUID
	BatchID    string
	Recipients []string
	Message    string
}

func (j SendBroadcast) Handle(ctx context.Context) error {
	return usecases.From(ctx).WhatsApp.DeliverBroadcast.Execute(ctx, j.DeviceID, j.BatchID, j.Recipients, j.Message)
}
