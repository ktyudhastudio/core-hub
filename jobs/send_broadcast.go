package jobs

import (
	"context"

	"app/usecases"
)

// SendBroadcast delivers the pending messages of one broadcast batch.
type SendBroadcast struct {
	BatchID string
}

func (j SendBroadcast) Handle(ctx context.Context) error {
	return usecases.From(ctx).WhatsApp.DeliverBroadcast.Execute(ctx, j.BatchID)
}
