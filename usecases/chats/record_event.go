package chats

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"

	"app/models"
	repo "app/repositories/chats"
)

// ErrInvalidEvent means the webhook body is not shaped as its event requires.
var ErrInvalidEvent = errors.New("invalid webhook event")

// Envelope is the webhook body: {id, event, occurredAt, data}.
type Envelope struct {
	ID         string          `json:"id"`
	Event      string          `json:"event"`
	OccurredAt time.Time       `json:"occurredAt"`
	Data       json.RawMessage `json:"data"`
}

type messageUpsert struct {
	ID        string    `json:"id"`
	JID       string    `json:"jid"`
	FromMe    bool      `json:"fromMe"`
	SenderJID *string   `json:"senderJid"`
	PushName  *string   `json:"pushName"`
	Type      string    `json:"type"`
	Text      *string   `json:"text"`
	Caption   *string   `json:"caption"`
	FileName  *string   `json:"fileName"`
	Mimetype  *string   `json:"mimetype"`
	Status    *string   `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	QuotedID  *string   `json:"quotedId"`
	IsNew     bool      `json:"isNew"`
}

type messageStatus struct {
	ID        string    `json:"id"`
	JID       string    `json:"jid"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

type chatUpsert struct {
	JID         string    `json:"jid"`
	Name        *string   `json:"name"`
	IsGroup     bool      `json:"isGroup"`
	UnreadCount int       `json:"unreadCount"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type chatRef struct {
	JID string `json:"jid"`
}

type contactUpdate struct {
	JID  string  `json:"jid"`
	Name *string `json:"name"`
}

type RecordEvent struct {
	Chats    repo.Chats
	Messages repo.Messages
	Events   repo.Events
}

// Execute applies one webhook delivery. It reports false for an event this service does not use.
// Applying is idempotent: message events are logged under deliveryID first, so a retry of the same
// delivery changes nothing, and a different delivery of the same message merges into its row.
func (u RecordEvent) Execute(ctx context.Context, deliveryID string, env Envelope) (bool, error) {
	switch env.Event {
	case "message.upsert", "message.status", "chat.upsert", "chat.delete", "chat.read", "contact.update":
	default:
		return false, nil
	}

	return true, db.Transaction(ctx, func(ctx context.Context) error {
		switch env.Event {
		case "message.upsert":
			return u.upsertMessage(ctx, deliveryID, env)
		case "message.status":
			return u.updateStatus(ctx, deliveryID, env)
		case "chat.upsert":
			var d chatUpsert
			if err := parse(env.Data, &d); err != nil || d.JID == "" {
				return ErrInvalidEvent
			}
			if d.UpdatedAt.IsZero() {
				d.UpdatedAt = time.Now()
			}
			return u.Chats.Upsert(ctx, d.JID, d.Name, d.IsGroup, max(d.UnreadCount, 0), d.UpdatedAt.UTC())
		case "chat.delete", "chat.read":
			var d chatRef
			if err := parse(env.Data, &d); err != nil || d.JID == "" {
				return ErrInvalidEvent
			}
			if env.Event == "chat.delete" {
				return u.Chats.Delete(ctx, d.JID)
			}
			return u.Chats.MarkRead(ctx, d.JID)
		default:
			var d contactUpdate
			if err := parse(env.Data, &d); err != nil || d.JID == "" || d.Name == nil {
				return ErrInvalidEvent
			}
			return u.Chats.Rename(ctx, d.JID, *d.Name)
		}
	})
}

func parse(data json.RawMessage, dst any) error {
	return json.Unmarshal(data, dst)
}

// logged appends the delivery to the event stream and reports false when it was already there.
func (u RecordEvent) logged(ctx context.Context, deliveryID string, env Envelope, jid, messageID string, fromMe *bool, status *string) (bool, error) {
	id, err := uuid.Parse(deliveryID)
	if err != nil {
		return false, ErrInvalidEvent
	}

	occurredAt := env.OccurredAt.UTC()
	if env.OccurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}

	return u.Events.Append(ctx, repo.Event{ID: id, Name: env.Event, JID: jid, MessageID: messageID, FromMe: fromMe, Status: status, OccurredAt: occurredAt})
}

func (u RecordEvent) upsertMessage(ctx context.Context, deliveryID string, env Envelope) error {
	var d messageUpsert
	if err := parse(env.Data, &d); err != nil || d.ID == "" || d.JID == "" || d.Timestamp.IsZero() {
		return ErrInvalidEvent
	}

	if fresh, err := u.logged(ctx, deliveryID, env, d.JID, d.ID, &d.FromMe, d.Status); err != nil || !fresh {
		return err
	}

	incoming := models.WhatsAppMessage{MessageID: d.ID, JID: d.JID, MessageAt: d.Timestamp.UTC(), FromMe: d.FromMe, SenderJID: d.SenderJID,
		PushName: d.PushName, Type: cmp.Or(d.Type, "text"), Text: d.Text, Caption: d.Caption, FileName: d.FileName, Mimetype: d.Mimetype,
		Status: d.Status, QuotedID: d.QuotedID}

	existing, err := u.Messages.Find(ctx, d.JID, d.ID)
	if err != nil {
		return err
	}

	// A message is new to us when no row exists, or only the stub a status event left behind.
	arrived := existing == nil || existing.Type == models.MessageUnknown
	switch {
	case existing == nil:
		err = u.Messages.Insert(ctx, incoming)
	default:
		err = u.Messages.Update(ctx, merge(*existing, incoming))
	}
	if err != nil {
		return err
	}

	var name *string
	if !d.FromMe && !strings.HasSuffix(d.JID, "@g.us") {
		name = d.PushName
	}
	if err := u.Chats.Ensure(ctx, d.JID, name, strings.HasSuffix(d.JID, "@g.us")); err != nil {
		return err
	}

	unread := arrived && d.IsNew && !d.FromMe && (d.Status == nil || *d.Status == "incoming")

	return u.Chats.Touch(ctx, d.JID, d.ID, incoming.MessageAt, unread)
}

func (u RecordEvent) updateStatus(ctx context.Context, deliveryID string, env Envelope) error {
	var d messageStatus
	if err := parse(env.Data, &d); err != nil || d.ID == "" || d.JID == "" || d.Status == "" {
		return ErrInvalidEvent
	}

	if fresh, err := u.logged(ctx, deliveryID, env, d.JID, d.ID, nil, &d.Status); err != nil || !fresh {
		return err
	}

	existing, err := u.Messages.Find(ctx, d.JID, d.ID)
	if err != nil {
		return err
	}

	if existing == nil {
		at := d.Timestamp.UTC()
		if d.Timestamp.IsZero() {
			at = time.Now().UTC()
		}

		return u.Messages.Insert(ctx, models.WhatsAppMessage{MessageID: d.ID, JID: d.JID, MessageAt: at, Type: models.MessageUnknown, Status: &d.Status})
	}

	existing.Status = forward(existing.Status, &d.Status)

	return u.Messages.Update(ctx, *existing)
}

// merge keeps what we know: a field the new event leaves empty does not erase the stored one.
func merge(old, in models.WhatsAppMessage) models.WhatsAppMessage {
	in.SenderJID = cmp.Or(in.SenderJID, old.SenderJID)
	in.PushName = cmp.Or(in.PushName, old.PushName)
	in.Text = cmp.Or(in.Text, old.Text)
	in.Caption = cmp.Or(in.Caption, old.Caption)
	in.FileName = cmp.Or(in.FileName, old.FileName)
	in.Mimetype = cmp.Or(in.Mimetype, old.Mimetype)
	in.QuotedID = cmp.Or(in.QuotedID, old.QuotedID)
	in.Status = forward(old.Status, in.Status)

	return in
}

var statusRank = map[string]int{models.MessagePending: 1, models.MessageSent: 2, models.MessageDelivered: 3, models.MessageRead: 4}

// forward gives the status after an update: it only moves pending, sent, delivered, read, and failed wins and stays.
func forward(old, next *string) *string {
	switch {
	case next == nil:
		return old
	case old == nil:
		return next
	case *old == models.MessageFailed:
		return old
	case *next == models.MessageFailed, statusRank[*next] > statusRank[*old]:
		return next
	}

	return old
}
