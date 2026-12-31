package whatsapp

import (
	"context"
	"uuid"
)

type GetStatus struct{ Repo Repository }

func (u GetStatus) Execute(ctx context.Context, device uuid.UUID) (Status, error) {
	return u.Repo.Status(ctx, device)
}
