package whatsapp

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/queue"

	"app/utils/integrations/whatsapp"
)

// gatewayProvider is implemented by the application services. Asking for it by interface keeps
// this package from importing usecases, which import this job to dispatch it.
type gatewayProvider interface {
	WhatsAppGateway() whatsapp.Client
}

type SendMessage struct {
	To      string
	Message string
}

func (j SendMessage) Handle(ctx context.Context) error {
	gateway := laravel.ServicesOf[gatewayProvider](ctx).WhatsAppGateway()

	if err := gateway.SendMessage(ctx, j.To, j.Message); err != nil {
		return fmt.Errorf("send whatsapp message: %w", err)
	}

	return nil
}

func (SendMessage) JobOptions() queue.Options {
	return queue.Options{
		Queue:   "whatsapp",
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
		Timeout: 2 * time.Minute,
	}
}

func (j SendMessage) Failed(ctx context.Context, err error) error {
	slog.ErrorContext(ctx, "whatsapp.SendMessage failed permanently",
		"queue", "whatsapp",
		"to", j.To,
		"tries", j.JobOptions().Tries,
		"error", err,
	)

	return nil
}
