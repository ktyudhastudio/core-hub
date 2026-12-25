package chats

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
)

type Events struct{}

func NewEvents() Events {
	return Events{}
}

// Event is one line of the analytics stream. It never carries message text.
type Event struct {
	ID         uuid.UUID
	Name       string
	JID        string
	MessageID  string
	FromMe     *bool
	Status     *string
	OccurredAt time.Time
}

// Append adds the event and reports false when the same delivery (same id and time) was already recorded.
func (Events) Append(ctx context.Context, e Event) (bool, error) {
	res, err := db.Exec(ctx, `insert into whatsapp_message_events (event_id, event, jid, message_id, from_me, status, occurred_at)
		values (?, ?, ?, ?, ?, ?, ?) on conflict (event_id, occurred_at) do nothing`,
		e.ID, e.Name, e.JID, e.MessageID, e.FromMe, e.Status, e.OccurredAt)
	if err != nil {
		return false, err
	}

	added, err := res.RowsAffected()

	return added > 0, err
}
