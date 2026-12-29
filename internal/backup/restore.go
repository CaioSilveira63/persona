package backup

import (
	"context"
	"errors"
	"io"
	"log"
	"os"

	"github.com/CaioSilveira63/persona/internal/store"
)

// staged is a checked copy waiting beside the database for the next start.
func (b *Backups) staged() string { return b.db + ".restore" }

// Stage checks a stored backup and leaves it ready for Apply. The running
// database is not touched.
func (b *Backups) Stage(ctx context.Context, name string) error {
	file, err := b.Path(name)
	if err != nil {
		return err
	}
	in, err := os.Open(file)
	if err != nil {
		return err
	}
	defer in.Close()
	return b.StageFrom(ctx, in)
}

// StageFrom is Stage for a backup that comes from elsewhere.
func (b *Backups) StageFrom(ctx context.Context, in io.Reader) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return replace(ctx, b.staged(), func(ctx context.Context, to string) error {
		out, err := os.OpenFile(to, os.O_WRONLY|os.O_TRUNC, 0)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		if err = errors.Join(err, out.Close()); err != nil {
			return err
		}
		return store.Check(ctx, to)
	})
}

// Apply puts a staged backup in place of the database. It runs before the
// database is opened and does nothing when none is staged. Stopped halfway, it
// starts over the next time: the last step is a single rename.
func (b *Backups) Apply(ctx context.Context) error {
	if _, err := os.Stat(b.staged()); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	_, err := os.Stat(b.db)
	exists := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	readable := exists
	if exists {
		if err := b.keepCurrent(ctx); err != nil {
			log.Printf("the current database cannot be backed up: %v", err)
			readable = false
		}
	}
	if err := b.finish(ctx, exists, readable); err != nil {
		// Better to start with what is there than not to start at all.
		log.Printf("backup not restored: %v", err)
		return os.Remove(b.staged())
	}
	if exists && !readable {
		if err := b.setAside(); err != nil {
			return err
		}
	}
	if err := os.Rename(b.staged(), b.db); err != nil {
		return err
	}
	log.Print("backup restored")
	return nil
}

// keepCurrent backs up the database about to be replaced. It may have a schema
// this program does not know, when the restore undoes an upgrade.
func (b *Backups) keepCurrent(ctx context.Context) error {
	_, err := b.add(ctx, BeforeRestore, func(ctx context.Context, to string) error {
		return store.SnapshotFile(ctx, b.db, to)
	})
	return err
}

// finish upgrades the staged copy and settles who can get in.
func (b *Backups) finish(ctx context.Context, exists, readable bool) error {
	db, err := store.Open(b.staged())
	if err != nil {
		return err
	}
	if readable {
		if err = db.KeepAccess(ctx, b.db); err != nil {
			log.Printf("the current connections cannot be kept: %v", err)
		}
	}
	if err != nil || (exists && !readable) {
		// What was revoked since the backup is unknown, so nobody stays connected.
		err = db.DropConnections(ctx)
	}
	if err == nil {
		err = db.Audit(ctx, "server", "backup.restore", "")
	}
	return errors.Join(err, db.Close())
}

// setAside keeps the files of a database that cannot be read.
func (b *Backups) setAside() error {
	suffix := ".damaged-" + b.now().UTC().Format(stamp)
	for _, part := range []string{"-wal", "-shm", ""} {
		if err := os.Rename(b.db+part, b.db+suffix+part); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
