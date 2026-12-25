// Package chats holds the use cases for WhatsApp chat history: reading it, and recording what the
// whatsapp-baileys webhook reports.
package chats

import (
	"time"

	repo "app/repositories/chats"
)

// LastMessage is the newest message of a chat, as the chat list shows it.
type LastMessage struct {
	ID        string
	FromMe    bool
	Type      string
	Text      *string
	FileName  *string
	Status    *string
	Timestamp time.Time
}

type Chat struct {
	JID         string
	Name        *string
	IsGroup     bool
	UnreadCount int
	LastMessage *LastMessage
	UpdatedAt   time.Time
}

type Usecases struct {
	ListChats     ListChats
	ListMessages  ListMessages
	VerifyWebhook VerifyWebhook
	RecordEvent   RecordEvent
	MessageStats  MessageStats
}

// New wires the use cases. A blank secret turns the webhook off.
func New(webhookSecret string) Usecases {
	chats, messages, events := repo.NewChats(), repo.NewMessages(), repo.NewEvents()

	return Usecases{
		ListChats:     ListChats{Chats: chats},
		ListMessages:  ListMessages{Messages: messages},
		VerifyWebhook: VerifyWebhook{Secret: webhookSecret},
		RecordEvent:   RecordEvent{Chats: chats, Messages: messages, Events: events},
		MessageStats:  MessageStats{Messages: messages},
	}
}
