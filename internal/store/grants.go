package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// A grant turns a connection into an OAuth sign-in: its access token is short
// lived and a rotating refresh token buys the next one. Each refresh also pushes
// the end of the connection further, so one in use never asks to sign in again.

// Lifetimes are what a grant gets when created and at each refresh.
type Lifetimes struct{ Access, Idle time.Duration }

// AddGrant creates a connection for an app that signed in.
func (s *Store) AddGrant(ctx context.Context, name, client string, access, refresh []byte, l Lifetimes) (int64, error) {
	var id int64
	err := s.Tx(ctx, func(tx *sql.Tx) (err error) {
		if id, err = s.addToken(ctx, tx, name, access, l.Idle); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO grants(token_id,client,refresh,access_until) VALUES(?,?,?,?)`,
			id, client, refresh, s.Now().Add(l.Access).Unix())
		return err
	})
	return id, err
}

// RefreshGrant replaces both tokens of the connection holding this refresh
// token. ok is false when it is unknown, used, revoked or of another client.
func (s *Store) RefreshGrant(ctx context.Context, client string, old, access, refresh []byte, l Lifetimes) (ok bool, err error) {
	now := s.Now()
	err = s.Tx(ctx, func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, `SELECT g.token_id FROM grants g JOIN tokens t ON t.id=g.token_id
			WHERE g.refresh=? AND g.client=? AND t.expires_at>?`, old, client, now.Unix()).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE tokens SET hash=?,expires_at=? WHERE id=?`,
			access, now.Add(l.Idle).Unix(), id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE grants SET refresh=?,access_until=? WHERE token_id=?`,
			refresh, now.Add(l.Access).Unix(), id)
		ok = err == nil
		return err
	})
	return ok && err == nil, err
}
