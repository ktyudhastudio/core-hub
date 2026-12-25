// Package whatsapp holds the WhatsApp use cases, one action per file.
// It defines what the business needs from a WhatsApp provider; repositories/whatsapp implements it,
// so changing the provider never touches the use cases or the HTTP handlers.
package whatsapp

import (
	"context"
	"errors"
	"time"
)

// ErrUnavailable means the provider could not be reached or is not connected to WhatsApp.
var ErrUnavailable = errors.New("whatsapp provider unavailable")

// Media is a file to send. To is a phone number (0812…, +62812…) or a chat or group id.
type Media struct {
	To      string
	Name    string
	Data    []byte
	Caption string
}

// Status is the provider's connection to WhatsApp.
type Status struct {
	Connected bool
}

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

// Chats is one page of chats; Total counts all chats matching the search.
type Chats struct {
	Items []Chat
	Total int
}

type ChatMessage struct {
	ID        string
	JID       string
	FromMe    bool
	SenderJID *string
	PushName  *string
	Type      string
	Text      *string
	Caption   *string
	FileName  *string
	Mimetype  *string
	Status    *string
	Timestamp time.Time
	QuotedID  *string
}

// ChatMessages is a page of messages, newest first. NextBefore is the cursor for older ones, nil at the end.
type ChatMessages struct {
	Items      []ChatMessage
	NextBefore *string
}

type Repository interface {
	ListChats(ctx context.Context, search string, page, limit int) (Chats, error)
	ListMessages(ctx context.Context, jid string, limit int, before string) (ChatMessages, error)
	SendText(ctx context.Context, to, text string) error
	SendMedia(ctx context.Context, media Media) error
	Status(ctx context.Context) (Status, error)
	// Forward passes any other provider feature through as is; see Request.
	Forward(ctx context.Context, req Request) (Reply, error)
}

type Usecases struct {
	SendMessage      SendMessage
	SendMedia        SendMedia
	Status           GetStatus
	ListChats        ListChats
	ListMessages     ListMessages
	Forward          Forward
	DeliverBroadcast DeliverBroadcast
}

// New wires the use cases. Pause is the wait between two sends of a broadcast, so the provider is not hammered.
func New(repo Repository, pause time.Duration) Usecases {
	return Usecases{
		SendMessage:      SendMessage{Repo: repo},
		SendMedia:        SendMedia{Repo: repo},
		Status:           GetStatus{Repo: repo},
		ListChats:        ListChats{Repo: repo},
		ListMessages:     ListMessages{Repo: repo},
		Forward:          Forward{Repo: repo},
		DeliverBroadcast: DeliverBroadcast{Repo: repo, Pause: pause},
	}
}
