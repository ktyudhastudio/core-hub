package whatsapp

import "context"

type SendMedia struct{ Repo Repository }

func (u SendMedia) Execute(ctx context.Context, media Media) error {
	return u.Repo.SendMedia(ctx, media)
}
