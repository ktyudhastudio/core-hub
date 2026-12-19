package whatsapp

import "context"

type GetStatus struct{ Repo Repository }

func (u GetStatus) Execute(ctx context.Context) (Status, error) {
	return u.Repo.Status(ctx)
}
