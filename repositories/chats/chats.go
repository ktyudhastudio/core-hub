// Package chats is the data layer for WhatsApp chat history, fed by the whatsapp-baileys webhook.
// Messages are plain SQL on purpose: the upserts merge fields and the tables may become hypertables.
package chats

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/pagination"
)

type Chats struct{}

func NewChats() Chats {
	return Chats{}
}

// Row is a chat with its last message, as the chat list shows it. The last message is nil for an empty chat.
type Row struct {
	JID         string
	Name        *string
	IsGroup     bool
	UnreadCount int
	UpdatedAt   time.Time

	LastID        *string
	LastFromMe    *bool
	LastType      *string
	LastText      *string
	LastFileName  *string
	LastStatus    *string
	LastMessageAt *time.Time
}

// Paginate lists chats, the most recently active first. Search matches the name or the jid.
func (Chats) Paginate(ctx context.Context, page pagination.Page, search string) (*pagination.Paginator[Row], error) {
	where, args := "", []any{}
	if search != "" {
		where = " where (c.name ilike ? or c.jid ilike ?)"
		pattern := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(search) + "%"
		args = append(args, pattern, pattern)
	}

	total, err := db.SelectOne[int](ctx, "select count(*) from whatsapp_chats c"+where, args...)
	if err != nil {
		return nil, err
	}

	rows, err := db.Select[Row](ctx, `select c.jid, c.name, c.is_group, c.unread_count,
			coalesce(c.last_message_at, c.updated_at) as updated_at,
			m.message_id as last_id, m.from_me as last_from_me, m.type as last_type, m.text as last_text,
			m.file_name as last_file_name, m.status as last_status, m.message_at as last_message_at
		from whatsapp_chats c
		left join whatsapp_messages m on m.jid = c.jid and m.message_id = c.last_message_id`+where+`
		order by coalesce(c.last_message_at, c.updated_at) desc, c.id desc
		limit ? offset ?`, append(args, page.Size, (page.Number-1)*page.Size)...)
	if err != nil {
		return nil, err
	}

	return pagination.New(rows, total, page), nil
}

// Ensure creates the chat if it is new; an existing chat is left as it is.
func (Chats) Ensure(ctx context.Context, jid string, name *string, isGroup bool) error {
	now := time.Now().UTC()
	_, err := db.Exec(ctx, `insert into whatsapp_chats (jid, name, is_group, unread_count, created_at, updated_at)
		values (?, ?, ?, 0, ?, ?) on conflict (jid) do nothing`, jid, name, isGroup, now, now)

	return err
}

// Upsert writes what the provider reports about a chat; a missing name keeps the one we have.
func (Chats) Upsert(ctx context.Context, jid string, name *string, isGroup bool, unread int, updatedAt time.Time) error {
	_, err := db.Exec(ctx, `insert into whatsapp_chats (jid, name, is_group, unread_count, created_at, updated_at)
		values (?, ?, ?, ?, ?, ?)
		on conflict (jid) do update set name = coalesce(excluded.name, whatsapp_chats.name),
			is_group = excluded.is_group, unread_count = excluded.unread_count, updated_at = excluded.updated_at`,
		jid, name, isGroup, unread, time.Now().UTC(), updatedAt)

	return err
}

// Touch makes a message the last of its chat unless a newer one already is, and counts it as unread when asked.
func (Chats) Touch(ctx context.Context, jid, messageID string, at time.Time, unread bool) error {
	increment := 0
	if unread {
		increment = 1
	}

	_, err := db.Exec(ctx, `update whatsapp_chats set
			last_message_id = case when last_message_at is null or last_message_at <= ? then ? else last_message_id end,
			last_message_at = case when last_message_at is null or last_message_at <= ? then ? else last_message_at end,
			unread_count = unread_count + ?
		where jid = ?`, at, messageID, at, at, increment, jid)

	return err
}

func (Chats) Rename(ctx context.Context, jid, name string) error {
	_, err := db.Exec(ctx, "update whatsapp_chats set name = ? where jid = ?", name, jid)

	return err
}

func (Chats) MarkRead(ctx context.Context, jid string) error {
	_, err := db.Exec(ctx, "update whatsapp_chats set unread_count = 0 where jid = ?", jid)

	return err
}

// Delete removes the chat with its messages. The event stream keeps its history.
func (Chats) Delete(ctx context.Context, jid string) error {
	if _, err := db.Exec(ctx, "delete from whatsapp_messages where jid = ?", jid); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "delete from whatsapp_chats where jid = ?", jid)

	return err
}
