package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Token is one connection credential; only its hash is stored.
type Token struct {
	ID   int64
	Name string
	// App marks a connection signed in through OAuth: see grants.go.
	App                        bool
	Created, Expires, LastUsed time.Time
}

// MaxTokens bounds how many connections can exist.
const MaxTokens = 50

// AddToken stores a token hash. Expired tokens are purged first.
func (s *Store) AddToken(ctx context.Context, name string, hash []byte, ttl time.Duration) (int64, error) {
	var id int64
	err := s.Tx(ctx, func(tx *sql.Tx) (err error) {
		id, err = s.addToken(ctx, tx, name, hash, ttl)
		return err
	})
	return id, err
}

func (s *Store) addToken(ctx context.Context, tx *sql.Tx, name string, hash []byte, ttl time.Duration) (int64, error) {
	now := s.Now()
	if _, err := tx.ExecContext(ctx, `DELETE FROM tokens WHERE expires_at<=?`, now.Unix()); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM grants WHERE token_id NOT IN (SELECT id FROM tokens)`); err != nil {
		return 0, err
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM tokens`).Scan(&count); err != nil {
		return 0, err
	}
	if count >= MaxTokens {
		return 0, errors.New("too many connections; revoke one first")
	}
	var id int64
	err := tx.QueryRowContext(ctx, `INSERT INTO tokens(name,hash,created_at,expires_at) VALUES(?,?,?,?) RETURNING id`,
		name, hash, now.Unix(), now.Add(ttl).Unix()).Scan(&id)
	return id, err
}

// UseToken returns the live token with this hash and marks it used.
func (s *Store) UseToken(ctx context.Context, hash []byte) (Token, bool, error) {
	var t Token
	var used int64
	now := s.Now().Unix()
	err := s.db.QueryRowContext(ctx,
		`SELECT t.id,t.name,t.last_used,g.token_id IS NOT NULL FROM tokens t LEFT JOIN grants g ON g.token_id=t.id
		WHERE t.hash=? AND t.expires_at>? AND (g.token_id IS NULL OR g.access_until>?)`,
		hash, now, now).Scan(&t.ID, &t.Name, &used, &t.App)
	if errors.Is(err, sql.ErrNoRows) {
		return t, false, nil
	}
	if err == nil && stale(used, now) {
		_, err = s.db.ExecContext(ctx, `UPDATE tokens SET last_used=? WHERE id=?`, now, t.ID)
	}
	return t, err == nil, err
}

// stale reports whether a recorded use is old enough to be written again.
func stale(used, now int64) bool { return now-used >= int64(useStep/time.Second) || used > now }

// Tokens lists live connections.
func (s *Store) Tokens(ctx context.Context) ([]Token, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,name,created_at,expires_at,last_used,EXISTS(SELECT 1 FROM grants WHERE token_id=tokens.id)
		FROM tokens WHERE expires_at>? ORDER BY id`, s.Now().Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Token
	for rows.Next() {
		var t Token
		var c, e, u int64
		if err := rows.Scan(&t.ID, &t.Name, &c, &e, &u, &t.App); err != nil {
			return nil, err
		}
		t.Created, t.Expires = time.Unix(c, 0).UTC(), time.Unix(e, 0).UTC()
		if u > 0 {
			t.LastUsed = time.Unix(u, 0).UTC()
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// RevokeToken deletes a token; id 0 revokes all.
func (s *Store) RevokeToken(ctx context.Context, id int64) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM tokens WHERE ?=0 OR id=?`, id, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
