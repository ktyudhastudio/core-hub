package whatsapp

import "context"

// SendPrivate sends text that must not be kept, such as a one-time password, so it is never logged.
type SendPrivate struct{ Repo Repository }

func (u SendPrivate) Execute(ctx context.Context, to, text string) error {
	return u.Repo.SendText(ctx, to, text)
}
