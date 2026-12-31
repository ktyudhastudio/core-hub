package whatsapp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"uuid"
)

// Request is a call passed on to the provider unchanged: its path, query and body are the provider's own.
type Request struct {
	Device      uuid.UUID
	Method      string
	Path        string
	Query       url.Values
	Body        []byte
	ContentType string
}

// Reply is the provider's answer: Data as it sent it, plus any other top-level fields (e.g. nextBefore).
type Reply struct {
	Data  json.RawMessage
	Extra map[string]json.RawMessage
}

// Rejected means the provider refused the call as invalid (a 4xx); Message is its own explanation.
type Rejected struct {
	Status  int
	Message string
}

func (e *Rejected) Error() string {
	return fmt.Sprintf("whatsapp provider rejected the request (HTTP %d): %s", e.Status, e.Message)
}

type Forward struct{ Repo Repository }

func (u Forward) Execute(ctx context.Context, req Request) (Reply, error) {
	return u.Repo.Forward(ctx, req)
}
