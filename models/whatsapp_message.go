package models

import "time"

// Statuses of a logged WhatsApp message. A broadcast row is pending until the queue worker has tried it.
const (
	MessagePending = "pending"
	MessageSent    = "sent"
	MessageFailed  = "failed"
)

const (
	MessageText  = "text"
	MessageMedia = "media"
)

// WhatsAppMessage logs one outgoing message. Only messages sent through CORE are logged:
// the WhatsApp provider offers no way to read what was sent elsewhere or what people replied.
type WhatsAppMessage struct {
	ID        int64     `json:"id"`
	UserID    *int64    `json:"user_id"`
	To        string    `json:"to"`
	Kind      string    `json:"kind"`
	Body      *string   `json:"body"`
	FileName  *string   `json:"file_name"`
	Status    string    `json:"status"`
	Error     *string   `json:"error"`
	BatchID   *string   `json:"batch_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (WhatsAppMessage) TableName() string {
	return "whatsapp_messages"
}
