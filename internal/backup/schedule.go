package backup

import (
	"context"
	"log"
	"time"

	"github.com/CaioSilveira63/persona/internal/store"
)

// Run makes the daily backup until ctx ends. It looks every hour, so a server
// that was off catches up and a failure is tried again.
func (b *Backups) Run(ctx context.Context, db *store.Store) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		if err := b.daily(ctx, db); err != nil && ctx.Err() == nil {
			log.Printf("daily backup failed: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (b *Backups) daily(ctx context.Context, db *store.Store) error {
	all, err := b.List()
	if err != nil {
		return err
	}
	today := b.now().UTC().Format(time.DateOnly)
	for _, x := range all {
		if x.Kind == Daily && x.At.Format(time.DateOnly) == today {
			return nil
		}
	}
	_, err = b.Create(ctx, db, Daily)
	return err
}
