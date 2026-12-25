package chats

import (
	"context"

	"app/models"
	repo "app/repositories/chats"
)

type ListMessages struct{ Messages repo.Messages }

// ErrInvalidCursor is returned for a ?before= that this service did not hand out.
var ErrInvalidCursor = repo.ErrInvalidCursor

// MessagesPage is a page of messages, newest first. NextBefore is the cursor for older ones, nil at the end.
type MessagesPage struct {
	Items      []models.WhatsAppMessage
	NextBefore *string
}

func (u ListMessages) Execute(ctx context.Context, jid string, limit int, before string) (MessagesPage, error) {
	cursor, err := repo.ParseCursor(before)
	if err != nil {
		return MessagesPage{}, err
	}

	items, err := u.Messages.Page(ctx, jid, limit+1, cursor)
	if err != nil {
		return MessagesPage{}, err
	}

	page := MessagesPage{Items: items}
	if len(items) > limit {
		page.Items = items[:limit]
		last := page.Items[limit-1]
		next := repo.Cursor{At: last.MessageAt, ID: last.MessageID}.String()
		page.NextBefore = &next
	}

	return page, nil
}
