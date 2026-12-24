// Package whatsapp holds the WhatsApp use cases, one action per file.
// It defines what the business needs from a WhatsApp provider; repositories/whatsapp implements it,
// so changing the provider never touches the use cases or the HTTP handlers.
//
// Every message sent through CORE is logged in whatsapp_messages. That log is all CORE knows:
// the provider has no inbound API here, so replies and messages sent elsewhere never show up.
package whatsapp

import (
	"context"
	"errors"
	"time"

	"app/models"
	logrepo "app/repositories/whatsapp/messages"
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

type Repository interface {
	SendText(ctx context.Context, to, text string) error
	SendMedia(ctx context.Context, media Media) error
	Status(ctx context.Context) (Status, error)
}

type Usecases struct {
	SendMessage      SendMessage
	SendMedia        SendMedia
	SendPrivate      SendPrivate
	Status           GetStatus
	ListMessages     ListMessages
	ListChats        ListChats
	CreateBroadcast  CreateBroadcast
	DeliverBroadcast DeliverBroadcast
	ShowBroadcast    ShowBroadcast
}

// New wires the use cases. Pause is the wait between two sends of a broadcast, so the provider is not hammered.
func New(repo Repository, pause time.Duration) Usecases {
	log := logrepo.New()

	return Usecases{
		SendMessage:      SendMessage{Repo: repo, Log: log},
		SendMedia:        SendMedia{Repo: repo, Log: log},
		SendPrivate:      SendPrivate{Repo: repo},
		Status:           GetStatus{Repo: repo},
		ListMessages:     ListMessages{Log: log},
		ListChats:        ListChats{Log: log},
		CreateBroadcast:  CreateBroadcast{Log: log},
		DeliverBroadcast: DeliverBroadcast{Repo: repo, Log: log, Pause: pause},
		ShowBroadcast:    ShowBroadcast{Log: log},
	}
}

// record logs the outcome of a send and hands back the send's own error.
func record(ctx context.Context, log logrepo.Repository, message models.WhatsAppMessage, sendErr error) error {
	message.Status = models.MessageSent
	if sendErr != nil {
		text := sendErr.Error()
		message.Status, message.Error = models.MessageFailed, &text
	}

	if err := log.Create(ctx, &message); err != nil && sendErr == nil {
		return err
	}

	return sendErr
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
