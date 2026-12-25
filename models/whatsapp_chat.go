package models

import "time"

// Statuses of a WhatsApp message, in the order they can only move forward. Failed can come at any point and stays.
const (
	MessagePending   = "pending"
	MessageSent      = "sent"
	MessageDelivered = "delivered"
	MessageRead      = "read"
	MessageFailed    = "failed"
)

// MessageUnknown is the type of a row made by a status that arrived before its message; the message fills it in.
const MessageUnknown = "unknown"

// WhatsAppChat is one conversation, as reported by the whatsapp-baileys webhook.
type WhatsAppChat struct {
	ID            int64      `json:"id"`
	JID           string     `json:"jid" db:"jid"`
	Name          *string    `json:"name"`
	IsGroup       bool       `json:"is_group"`
	UnreadCount   int        `json:"unread_count"`
	LastMessageID *string    `json:"last_message_id"`
	LastMessageAt *time.Time `json:"last_message_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (WhatsAppChat) TableName() string {
	return "whatsapp_chats"
}

// WhatsAppMessage has no id and no foreign keys so the table can be partitioned on MessageAt.
// A message is identified by (JID, MessageID).
type WhatsAppMessage struct {
	MessageID  string    `json:"message_id"`
	JID        string    `json:"jid" db:"jid"`
	MessageAt  time.Time `json:"message_at"`
	FromMe     bool      `json:"from_me"`
	SenderJID  *string   `json:"sender_jid" db:"sender_jid"`
	PushName   *string   `json:"push_name"`
	Type       string    `json:"type"`
	Text       *string   `json:"text"`
	Caption    *string   `json:"caption"`
	FileName   *string   `json:"file_name"`
	Mimetype   *string   `json:"mimetype"`
	Status     *string   `json:"status"`
	QuotedID   *string   `json:"quoted_id"`
	ReceivedAt time.Time `json:"received_at"`
}

func (WhatsAppMessage) TableName() string {
	return "whatsapp_messages"
}
