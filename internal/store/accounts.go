package store

import (
	"context"
	"database/sql"
	"errors"
)

// BackupKey encrypts backups. Private is itself encrypted with the password.
type BackupKey struct {
	Public  string
	Private []byte
}

// User returns the single account; ok is false while none is set.
func (s *Store) User(ctx context.Context) (name, hash string, ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT name,hash FROM user WHERE id=1`).Scan(&name, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	return name, hash, err == nil, err
}

// SetUser creates or replaces the single account and signs every device out.
// The key is the one made with the same password.
func (s *Store) SetUser(ctx context.Context, name, hash string, key BackupKey) error {
	return s.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM devices`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO user VALUES(1,?,?)`, name, hash); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO backup_key VALUES(1,?,?)`, key.Public, key.Private)
		return err
	})
}

// CreateUser sets the single account only if there is none. The key is the one
// made with the same password.
func (s *Store) CreateUser(ctx context.Context, name, hash string, key BackupKey) (created bool, err error) {
	err = s.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO user VALUES(1,?,?) ON CONFLICT DO NOTHING`, name, hash)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if created = n == 1; err != nil || !created {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT OR REPLACE INTO backup_key VALUES(1,?,?)`, key.Public, key.Private)
		return err
	})
	return created, err
}

// BackupKey returns the key of the account; ok is false for an account from
// before backups had one, until its next sign-in.
func (s *Store) BackupKey(ctx context.Context) (key BackupKey, ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT public,private FROM backup_key WHERE id=1`).Scan(&key.Public, &key.Private)
	if errors.Is(err, sql.ErrNoRows) {
		return key, false, nil
	}
	return key, err == nil, err
}

// AddBackupKey gives a key to an account without one, unless its password
// changed since hash was read.
func (s *Store) AddBackupKey(ctx context.Context, hash string, key BackupKey) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO backup_key SELECT 1,?,? FROM user WHERE hash=?`,
		key.Public, key.Private, hash)
	return err
}
