package whatsapp

import (
	"context"
	"math/rand/v2"
	"time"

	"app/models"
	logrepo "app/repositories/whatsapp/messages"
)

type DeliverBroadcast struct {
	Repo  Repository
	Log   logrepo.Repository
	Pause time.Duration
}

// Execute sends every pending message of a batch one after another, pausing between sends.
// A failed recipient is logged and the rest still go out; only a cancelled context stops early.
func (u DeliverBroadcast) Execute(ctx context.Context, batchID string) error {
	pending, err := u.Log.Pending(ctx, batchID)
	if err != nil {
		return err
	}

	for i := range pending {
		if i > 0 {
			if err := u.wait(ctx); err != nil {
				return err
			}
		}

		message := &pending[i]
		status, failure := models.MessageSent, (*string)(nil)
		if err := u.Repo.SendText(ctx, message.To, *message.Body); err != nil {
			text := err.Error()
			status, failure = models.MessageFailed, &text
		}

		if err := u.Log.Finish(ctx, message, status, failure); err != nil {
			return err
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
