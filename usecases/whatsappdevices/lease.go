package whatsappdevices

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	repo "app/repositories/whatsappdevices"
)

// LeaseTTL is how long a provider process that stopped renewing keeps others from running its devices.
const LeaseTTL = 60 * time.Second

type AcquireLease struct{ Devices repo.Devices }

// Execute gives owner the device, or renews its lease, and returns when the lease ends.
// Two processes running one login break it, so a live lease of another owner is ErrLeaseHeld.
func (u AcquireLease) Execute(ctx context.Context, id uuid.UUID, owner string) (time.Time, error) {
	now := date.Now(ctx).UTC()
	expiresAt := now.Add(LeaseTTL)

	err := db.Transaction(ctx, func(ctx context.Context) error {
		device, err := u.Devices.Lock(ctx, id)
		if err != nil {
			return err
		}
		if !ownedBy(device, owner) && device.LeaseOwner != nil && device.LeaseExpiresAt != nil && device.LeaseExpiresAt.After(now) {
			return ErrLeaseHeld
		}

		return u.Devices.Lease(ctx, device, owner, expiresAt)
	})

	return expiresAt, err
}

type ReleaseLease struct{ Devices repo.Devices }

// Execute gives the device up so another process can run it at once. Releasing a lease owner lost is a no-op.
func (u ReleaseLease) Execute(ctx context.Context, id uuid.UUID, owner string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		device, err := u.Devices.Lock(ctx, id)
		if err != nil || !ownedBy(device, owner) {
			return err
		}

		return u.Devices.Release(ctx, id)
	})
}

// Writer names a provider process and orders its writes: Seq grows with every write, and a retry keeps its Seq.
type Writer struct {
	Owner string
	Seq   int64
}

func ownedBy(device models.WhatsAppDevice, owner string) bool {
	return device.LeaseOwner != nil && *device.LeaseOwner == owner
}

// write runs fn for the lease owner only. A Seq already seen is skipped: it is a retry of an applied write, or one
// that was delayed on the way and would put an older login over a newer one.
func write(ctx context.Context, devices repo.Devices, id uuid.UUID, by Writer, fn func(context.Context) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		device, err := devices.Lock(ctx, id)
		if err != nil {
			return err
		}
		if !ownedBy(device, by.Owner) {
			return ErrLeaseHeld
		}
		if by.Seq <= device.WriteSeq {
			return nil
		}
		if err := fn(ctx); err != nil {
			return err
		}

		return devices.Set(ctx, id, db.Values{"write_seq": by.Seq})
	})
}
