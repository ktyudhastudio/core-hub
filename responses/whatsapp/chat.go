// Package whatsapp shapes WhatsApp chats and messages for JSON.
package whatsapp

import (
	"time"

	"app/models"
	"app/usecases/chats"
)

type LastMessage struct {
	ID        string    `json:"id"`
	FromMe    bool      `json:"from_me"`
	Type      string    `json:"type"`
	Text      *string   `json:"text"`
	FileName  *string   `json:"file_name"`
	Status    *string   `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

type Chat struct {
	JID         string       `json:"jid"`
	Name        *string      `json:"name"`
	IsGroup     bool         `json:"is_group"`
	UnreadCount int          `json:"unread_count"`
	LastMessage *LastMessage `json:"last_message"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

func NewChat(c chats.Chat) Chat {
	chat := Chat{JID: c.JID, Name: c.Name, IsGroup: c.IsGroup, UnreadCount: c.UnreadCount, UpdatedAt: c.UpdatedAt}
	if m := c.LastMessage; m != nil {
		chat.LastMessage = &LastMessage{ID: m.ID, FromMe: m.FromMe, Type: m.Type, Text: m.Text, FileName: m.FileName, Status: m.Status, Timestamp: m.Timestamp}
	}

	return chat
}

type Message struct {
	ID        string    `json:"id"`
	JID       string    `json:"jid"`
	FromMe    bool      `json:"from_me"`
	SenderJID *string   `json:"sender_jid"`
	PushName  *string   `json:"push_name"`
	Type      string    `json:"type"`
	Text      *string   `json:"text"`
	Caption   *string   `json:"caption"`
	FileName  *string   `json:"file_name"`
	Mimetype  *string   `json:"mimetype"`
	Status    *string   `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	QuotedID  *string   `json:"quoted_id"`
}

func NewMessage(m models.WhatsAppMessage) Message {
	return Message{ID: m.MessageID, JID: m.JID, FromMe: m.FromMe, SenderJID: m.SenderJID, PushName: m.PushName, Type: m.Type, Text: m.Text,
		Caption: m.Caption, FileName: m.FileName, Mimetype: m.Mimetype, Status: m.Status, Timestamp: m.MessageAt, QuotedID: m.QuotedID}
}
