package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Secret is one encrypted vault entry. The store never sees the plaintext value.
type Secret struct {
	Name, Description string
	Nonce, Data       []byte
	Updated           time.Time
}

// PutSecret creates or replaces an entry.
func (s *Store) PutSecret(ctx context.Context, tx Querier, e Secret) error {
	_, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO vault VALUES(?,?,?,?,?)`,
		e.Name, e.Description, e.Nonce, e.Data, s.Now().Unix())
	return err
}

// GetSecret returns one entry.
func (s *Store) GetSecret(ctx context.Context, tx Querier, name string) (Secret, error) {
	e := Secret{Name: name}
	var at int64
	err := tx.QueryRowContext(ctx, `SELECT description,nonce,data,updated_at FROM vault WHERE name=?`, name).
		Scan(&e.Description, &e.Nonce, &e.Data, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return e, fmt.Errorf("vault:%s: %w", name, ErrNotFound)
	}
	e.Updated = time.Unix(at, 0).UTC()
	return e, err
}

// Secrets lists every entry by name.
func (s *Store) Secrets(ctx context.Context, tx Querier) ([]Secret, error) {
	rows, err := tx.QueryContext(ctx, `SELECT name,description,nonce,data,updated_at FROM vault ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Secret
	for rows.Next() {
		var e Secret
		var at int64
		if err := rows.Scan(&e.Name, &e.Description, &e.Nonce, &e.Data, &at); err != nil {
			return nil, err
		}
		e.Updated = time.Unix(at, 0).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

// DeleteSecret removes an entry.
func (s *Store) DeleteSecret(ctx context.Context, tx Querier, name string) error {
	if _, err := s.GetSecret(ctx, tx, name); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM vault WHERE name=?`, name)
	return err
}
