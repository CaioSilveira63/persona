package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Limits on stored files, set in the web UI.
type Limits struct {
	File  int64 `json:"file"`  // bytes of one file
	Total int64 `json:"total"` // bytes of all of them
}

var defaultLimits = Limits{File: 50 << 20, Total: 5 << 30}

func setting(ctx context.Context, tx Querier, key string, fallback int64) (int64, error) {
	err := tx.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&fallback)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return fallback, err
}

func set(ctx context.Context, on execer, key string, value int64) error {
	_, err := on.ExecContext(ctx, `INSERT OR REPLACE INTO meta VALUES(?,?)`, key, value)
	return err
}

// Limits returns the limits on stored files.
func (s *Store) Limits(ctx context.Context, tx Querier) (l Limits, err error) {
	if l.File, err = setting(ctx, tx, "limit.file", defaultLimits.File); err == nil {
		l.Total, err = setting(ctx, tx, "limit.total", defaultLimits.Total)
	}
	return l, err
}

// SetLimits changes the limits. Files already stored stay.
func (s *Store) SetLimits(ctx context.Context, l Limits) error {
	if l.File < 1<<20 || l.Total < l.File || l.Total > 1<<50 {
		return errors.New("a file needs at least 1 MB, and the total at least the size of one file")
	}
	return s.Tx(ctx, func(tx *sql.Tx) error {
		return errors.Join(set(ctx, tx, "limit.file", l.File), set(ctx, tx, "limit.total", l.Total))
	})
}

// BackedUp records that a backup was handed over.
func (s *Store) BackedUp(ctx context.Context) error {
	return set(ctx, s.db, "backup.last", s.Now().Unix())
}

// LastBackup is when that last happened, zero for never.
func (s *Store) LastBackup(ctx context.Context, tx Querier) (time.Time, error) {
	at, err := setting(ctx, tx, "backup.last", 0)
	if at == 0 {
		return time.Time{}, err
	}
	return time.Unix(at, 0).UTC(), err
}
