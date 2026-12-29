package store

import (
	"context"
	"database/sql"
	"errors"
)

// User returns the single account; ok is false while none is set.
func (s *Store) User(ctx context.Context) (name, hash string, ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT name,hash FROM user WHERE id=1`).Scan(&name, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	return name, hash, err == nil, err
}

// SetUser creates or replaces the single account and signs every device out.
func (s *Store) SetUser(ctx context.Context, name, hash string) error {
	return s.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM devices`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO user VALUES(1,?,?)`, name, hash)
		return err
	})
}

// CreateUser sets the single account only if there is none.
func (s *Store) CreateUser(ctx context.Context, name, hash string) (created bool, err error) {
	err = s.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO user VALUES(1,?,?) ON CONFLICT DO NOTHING`, name, hash)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		created = n == 1
		return err
	})
	return created, err
}
