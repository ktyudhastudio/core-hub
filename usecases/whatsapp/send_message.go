package whatsapp

import (
	"context"
	"fmt"

	"go.laravel.com/queue"

	jobs "app/jobs/whatsapp"
)

// SendMessage queues a WhatsApp text; the whatsapp.SendMessage job delivers it.
type SendMessage struct{}

func (SendMessage) Execute(ctx context.Context, to, message string) (queue.JobID, error) {
	id, err := queue.Dispatch(ctx, jobs.SendMessage{To: to, Message: message})
	if err != nil {
		return "", fmt.Errorf("queue whatsapp message: %w", err)
	}

	return id, nil
}
