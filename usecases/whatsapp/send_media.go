package whatsapp

import (
	"context"
	"fmt"

	"go.laravel.com/queue"

	jobs "app/jobs/whatsapp"
)

// SendMedia queues a stored file for WhatsApp; the whatsapp.SendMedia job delivers it.
type SendMedia struct{}

func (SendMedia) Execute(ctx context.Context, to, path, caption string) (queue.JobID, error) {
	id, err := queue.Dispatch(ctx, jobs.SendMedia{To: to, Path: path, Caption: caption})
	if err != nil {
		return "", fmt.Errorf("queue whatsapp media: %w", err)
	}

	return id, nil
}
