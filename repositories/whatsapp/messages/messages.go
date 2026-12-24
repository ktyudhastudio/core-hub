// Package messages is the data layer for the log of WhatsApp messages sent through CORE.
package messages

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

const table = "whatsapp_messages"

type Repository struct{}

func New() Repository {
	return Repository{}
}

type Filter struct {
	Search  string
	Status  string
	To      string
	BatchID string
}

func (Repository) Create(ctx context.Context, message *models.WhatsAppMessage) error {
	return model.Create(ctx, message)
}

func (Repository) CreateMany(ctx context.Context, rows []models.WhatsAppMessage) error {
	return model.InsertMany(ctx, rows)
}

func (Repository) Finish(ctx context.Context, message *models.WhatsAppMessage, status string, failure *string) error {
	return model.Update(ctx, message, db.Values{"status": status, "error": failure})
}

func (Repository) Paginate(ctx context.Context, page pagination.Page, filter Filter) (*pagination.Paginator[models.WhatsAppMessage], error) {
	q := model.Query[models.WhatsAppMessage]()
	if filter.Search != "" {
		pattern := "%" + filter.Search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.WhatsAppMessage]) *model.Builder[models.WhatsAppMessage] {
			return q.WhereLike("to", pattern, false).OrWhereLike("body", pattern, false)
		})
	}
	if filter.Status != "" {
		q = q.Where("status", "=", filter.Status)
	}
	if filter.To != "" {
		q = q.Where("to", "=", filter.To)
	}
	if filter.BatchID != "" {
		q = q.Where("batch_id", "=", filter.BatchID)
	}

	return q.OrderByDesc("id").Paginate(ctx, page)
}

func (Repository) Pending(ctx context.Context, batchID string) ([]models.WhatsAppMessage, error) {
	return model.Query[models.WhatsAppMessage]().
		Where("batch_id", "=", batchID).
		Where("status", "=", models.MessagePending).
		OrderBy("id").
		Get(ctx)
}

func (Repository) Batch(ctx context.Context, batchID string) ([]models.WhatsAppMessage, error) {
	return model.Query[models.WhatsAppMessage]().Where("batch_id", "=", batchID).OrderBy("id").Get(ctx)
}

// Chat is the conversation with one recipient: its newest message and how many messages it holds.
type Chat struct {
	To            string
	MessagesCount int
	Last          models.WhatsAppMessage
}

type chatRow struct {
	To            string
	MessagesCount int
	LastID        int64
}

func (Repository) Chats(ctx context.Context, page pagination.Page, search string) (*pagination.Paginator[Chat], error) {
	q := db.Table(table).
		Select("to").
		SelectRaw("count(*) as messages_count").
		SelectRaw("max(id) as last_id").
		GroupBy("to").
		OrderByRaw("max(id) desc")
	if search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("to", pattern, false).OrWhereLike("body", pattern, false)
		})
	}

	rows, err := q.Paginate[chatRow](ctx, page)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(rows.Items()))
	for _, row := range rows.Items() {
		ids = append(ids, row.LastID)
	}

	last := map[int64]models.WhatsAppMessage{}
	if len(ids) > 0 {
		found, err := model.Query[models.WhatsAppMessage]().WhereIn("id", ids).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, message := range found {
			last[message.ID] = message
		}
	}

	return rows.Map(func(row chatRow) Chat {
		return Chat{To: row.To, MessagesCount: row.MessagesCount, Last: last[row.LastID]}
	}), nil
}

type Totals struct {
	Total  int
	Today  int
	Sent   int
	Failed int
}

func (Repository) Totals(ctx context.Context, startOfToday time.Time) (Totals, error) {
	var totals Totals
	var err error

	if totals.Total, err = model.Query[models.WhatsAppMessage]().Count(ctx); err != nil {
		return totals, err
	}
	if totals.Today, err = model.Query[models.WhatsAppMessage]().Where("created_at", ">=", startOfToday).Count(ctx); err != nil {
		return totals, err
	}
	if totals.Sent, err = model.Query[models.WhatsAppMessage]().Where("status", "=", models.MessageSent).Count(ctx); err != nil {
		return totals, err
	}
	totals.Failed, err = model.Query[models.WhatsAppMessage]().Where("status", "=", models.MessageFailed).Count(ctx)

	return totals, err
}

type DayCount struct {
	Day    string
	Status string
	Total  int
}

func (Repository) PerDay(ctx context.Context, since time.Time) ([]DayCount, error) {
	return db.Table(table).
		SelectRaw("to_char(created_at, 'YYYY-MM-DD') as day").
		Select("status").
		SelectRaw("count(*) as total").
		Where("created_at", ">=", since).
		GroupBy("day", "status").
		Get[DayCount](ctx)
}

func (Repository) Recent(ctx context.Context, limit int) ([]models.WhatsAppMessage, error) {
	return model.Query[models.WhatsAppMessage]().OrderByDesc("id").Limit(limit).Get(ctx)
}
