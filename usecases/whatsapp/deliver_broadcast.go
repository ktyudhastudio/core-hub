package whatsapp

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"time"
	"uuid"
)

type DeliverBroadcast struct {
	Repo  Repository
	Pause time.Duration
}

// Execute sends the message to every recipient one after another, pausing between sends.
// A failed recipient is only logged and the rest still go out; only a cancelled context stops early.
func (u DeliverBroadcast) Execute(ctx context.Context, device uuid.UUID, batchID string, recipients []string, text string) error {
	for i, to := range recipients {
		if i > 0 {
			if err := u.wait(ctx); err != nil {
				return err
			}
		}

		if err := u.Repo.SendText(ctx, device, to, text); err != nil {
			slog.WarnContext(ctx, "whatsapp broadcast send failed", "batch_id", batchID, "to", to, "error", err)
		}
	}

	return nil
}

func (u DeliverBroadcast) wait(ctx context.Context) error {
	if u.Pause <= 0 {
		return nil
	}

	timer := time.NewTimer(u.Pause + rand.N(u.Pause/2+1))
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
