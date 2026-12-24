// Package whatsapp shapes the WhatsApp message log for JSON.
package whatsapp

import (
	"time"

	"app/models"
	logrepo "app/repositories/whatsapp/messages"
)

type Message struct {
	ID        int64     `json:"id"`
	To        string    `json:"to"`
	Kind      string    `json:"kind"`
	Body      *string   `json:"body"`
	FileName  *string   `json:"file_name"`
	Status    string    `json:"status"`
	Error     *string   `json:"error"`
	BatchID   *string   `json:"batch_id"`
	CreatedAt time.Time `json:"created_at"`
}

func NewMessage(m models.WhatsAppMessage) Message {
	return Message{ID: m.ID, To: m.To, Kind: m.Kind, Body: m.Body, FileName: m.FileName, Status: m.Status, Error: m.Error, BatchID: m.BatchID, CreatedAt: m.CreatedAt}
}

type Chat struct {
	To            string `json:"to"`
	MessagesCount int    `json:"messages_count"`
	LastMessage   struct {
		Body      *string   `json:"body"`
		Kind      string    `json:"kind"`
		Status    string    `json:"status"`
		CreatedAt time.Time `json:"created_at"`
	} `json:"last_message"`
}

func NewChat(c logrepo.Chat) Chat {
	chat := Chat{To: c.To, MessagesCount: c.MessagesCount}
	chat.LastMessage.Body, chat.LastMessage.Kind = c.Last.Body, c.Last.Kind
	chat.LastMessage.Status, chat.LastMessage.CreatedAt = c.Last.Status, c.Last.CreatedAt

	return chat
}

type Result struct {
	To     string  `json:"to"`
	Status string  `json:"status"`
	Error  *string `json:"error"`
}

type Broadcast struct {
	BatchID string   `json:"batch_id"`
	Total   int      `json:"total"`
	Sent    int      `json:"sent"`
	Failed  int      `json:"failed"`
	Pending int      `json:"pending"`
	Results []Result `json:"results"`
}

func NewBroadcast(batchID string, rows []models.WhatsAppMessage) Broadcast {
	b := Broadcast{BatchID: batchID, Total: len(rows), Results: make([]Result, len(rows))}
	for i, row := range rows {
		b.Results[i] = Result{To: row.To, Status: row.Status, Error: row.Error}
		switch row.Status {
		case models.MessageSent:
			b.Sent++
		case models.MessageFailed:
			b.Failed++
		default:
			b.Pending++
		}
	}

	return b
}
