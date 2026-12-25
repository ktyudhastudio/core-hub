package chats

import (
	"context"

	"go.laravel.com/pagination"

	repo "app/repositories/chats"
)

type ListChats struct{ Chats repo.Chats }

func (u ListChats) Execute(ctx context.Context, page pagination.Page, search string) (*pagination.Paginator[Chat], error) {
	rows, err := u.Chats.Paginate(ctx, page, search)
	if err != nil {
		return nil, err
	}

	return rows.Map(func(row repo.Row) Chat {
		chat := Chat{JID: row.JID, Name: row.Name, IsGroup: row.IsGroup, UnreadCount: row.UnreadCount, UpdatedAt: row.UpdatedAt}
		if row.LastID != nil && row.LastMessageAt != nil {
			chat.LastMessage = &LastMessage{ID: *row.LastID, Type: deref(row.LastType), Text: row.LastText, FileName: row.LastFileName,
				Status: row.LastStatus, Timestamp: *row.LastMessageAt}
			chat.LastMessage.FromMe = row.LastFromMe != nil && *row.LastFromMe
		}

		return chat
	}), nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
