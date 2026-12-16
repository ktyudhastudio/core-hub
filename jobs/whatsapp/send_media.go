package whatsapp

import (
	"context"
	"fmt"
	"log/slog"
	"path"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
)

// SendMedia delivers a file kept in storage at Path, then removes it.
type SendMedia struct {
	To      string
	Path    string
	Caption string
}

func (j SendMedia) Handle(ctx context.Context) error {
	data, err := storage.Get(ctx, j.Path)
	if err != nil {
		return fmt.Errorf("read whatsapp media: %w", err)
	}

	gateway := laravel.ServicesOf[gatewayProvider](ctx).WhatsAppGateway()
	if err := gateway.SendMedia(ctx, j.To, path.Base(j.Path), data, j.Caption); err != nil {
		return fmt.Errorf("send whatsapp media: %w", err)
	}

	return storage.Delete(ctx, j.Path)
}

func (SendMedia) JobOptions() queue.Options {
	return queue.Options{
		Queue:   "whatsapp",
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
		Timeout: 5 * time.Minute,
	}
}

func (j SendMedia) Failed(ctx context.Context, err error) error {
	slog.ErrorContext(ctx, "whatsapp.SendMedia failed permanently",
		"queue", "whatsapp",
		"to", j.To,
		"tries", j.JobOptions().Tries,
		"error", err,
	)

	return storage.Delete(ctx, j.Path)
}
