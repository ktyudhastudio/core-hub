package chats

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/models"
)

type Messages struct{}

func NewMessages() Messages {
	return Messages{}
}

// Find locks and returns the message, or nil when there is none. Call it inside a transaction.
func (Messages) Find(ctx context.Context, jid, messageID string) (*models.WhatsAppMessage, error) {
	rows, err := db.Select[models.WhatsAppMessage](ctx,
		"select * from whatsapp_messages where jid = ? and message_id = ? limit 1 for update", jid, messageID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}

	return &rows[0], nil
}

func (Messages) Insert(ctx context.Context, m models.WhatsAppMessage) error {
	_, err := db.Exec(ctx, `insert into whatsapp_messages
		(message_id, jid, message_at, from_me, sender_jid, push_name, type, text, caption, file_name, mimetype, status, quoted_id)
		values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		on conflict (jid, message_id, message_at) do nothing`,
		m.MessageID, m.JID, m.MessageAt, m.FromMe, m.SenderJID, m.PushName, m.Type, m.Text, m.Caption, m.FileName, m.Mimetype, m.Status, m.QuotedID)

	return err
}

// Update replaces every field of the message found by Find, including its time.
func (Messages) Update(ctx context.Context, m models.WhatsAppMessage) error {
	_, err := db.Exec(ctx, `update whatsapp_messages set message_at = ?, from_me = ?, sender_jid = ?, push_name = ?, type = ?,
			text = ?, caption = ?, file_name = ?, mimetype = ?, status = ?, quoted_id = ?
		where jid = ? and message_id = ?`,
		m.MessageAt, m.FromMe, m.SenderJID, m.PushName, m.Type, m.Text, m.Caption, m.FileName, m.Mimetype, m.Status, m.QuotedID, m.JID, m.MessageID)

	return err
}

// Page reads up to limit messages of a chat, newest first, older than the cursor when one is given.
func (Messages) Page(ctx context.Context, jid string, limit int, before *Cursor) ([]models.WhatsAppMessage, error) {
	query := "select * from whatsapp_messages where jid = ? and type <> ?"
	args := []any{jid, models.MessageUnknown}
	if before != nil {
		query += " and (message_at, message_id) < (?, ?)"
		args = append(args, before.At, before.ID)
	}

	return db.Select[models.WhatsAppMessage](ctx, query+" order by message_at desc, message_id desc limit ?", append(args, limit)...)
}

// Totals counts messages by their own time, so it counts what people said, not when the webhook arrived.
type Totals struct {
	Total, Today, IncomingToday, OutgoingToday, FailedTotal int
}

func (Messages) Totals(ctx context.Context, startOfToday time.Time) (Totals, error) {
	return db.SelectOne[Totals](ctx, `select count(*) as total,
			count(*) filter (where message_at >= ?) as today,
			count(*) filter (where message_at >= ? and not from_me) as incoming_today,
			count(*) filter (where message_at >= ? and from_me) as outgoing_today,
			count(*) filter (where status = 'failed') as failed_total
		from whatsapp_messages where type <> 'unknown'`, startOfToday, startOfToday, startOfToday)
}

type DayCount struct {
	Day                        string
	Incoming, Outgoing, Failed int
}

func (Messages) PerDay(ctx context.Context, since time.Time) ([]DayCount, error) {
	return db.Select[DayCount](ctx, `select to_char(message_at, 'YYYY-MM-DD') as day,
			count(*) filter (where not from_me) as incoming,
			count(*) filter (where from_me) as outgoing,
			count(*) filter (where status = 'failed') as failed
		from whatsapp_messages where type <> 'unknown' and message_at >= ? group by day`, since)
}
