package broadcasts

import (
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/queue"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/v1/whatsapp/provider"
	"app/jobs"
	"app/models"
)

type NewBroadcast struct {
	Recipients []string `json:"recipients"`
	Message    string   `json:"message"`
}

func (f *NewBroadcast) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Recipients, rule.Required, rule.Min(1), rule.Max(100), rule.Each(rule.Required, rule.Max(64))),
		rule.Field(&f.Message, rule.Required, rule.Max(4096)),
	)
}

// Store queues a broadcast and answers 202 at once; a worker sends the messages with a pause between each.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("whatsapp broadcast")); err != nil {
		return web.Fail(err)
	}

	var form NewBroadcast
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	device, err := provider.Device(r)
	if err != nil {
		return provider.Fail(err)
	}

	recipients := unique(form.Recipients)

	batchID := str.UUID()

	if _, err := queue.Dispatch(r, jobs.SendBroadcast{DeviceID: device.ID, BatchID: batchID, Recipients: recipients, Message: form.Message}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"status": "success", "data": map[string]any{"batch_id": batchID, "total": len(recipients)}}).
		WithStatus(http.StatusAccepted)
}

func unique(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" && !slices.Contains(out, value) {
			out = append(out, value)
		}
	}

	return out
}
