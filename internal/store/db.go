// Package store keeps everything Persona owns in one SQLite database, except
// the bytes of files other than notes, which are in a bucket.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"time"

	_ "modernc.org/sqlite"
)

// useStep is how exact the last use of a connection or device is. Writing it on
// every request would turn each read into a write.
const useStep = time.Minute

// Store is the database handle. All access is serialized on one connection.
type Store struct {
	db  *sql.DB
	Now func() time.Time
	// Guard rejects file content that must never be stored (vault values).
	Guard func(ctx context.Context, tx *sql.Tx, content string) error
	// Redact strips vault values from content about to enter history.
	Redact func(ctx context.Context, tx *sql.Tx, content string) (string, error)
}

// Open creates or opens the database and seeds the root guide on first use.
func Open(path string) (*Store, error) {
	q := url.Values{}
	for _, p := range []string{"busy_timeout(5000)", "journal_mode(WAL)", "synchronous(NORMAL)", "secure_delete(1)",
		// Keeps the log beside the database near 1 MB.
		"wal_autocheckpoint(256)", "journal_size_limit(1048576)"} {
		q.Add("_pragma", p)
	}
	q.Set("_txlock", "immediate")
	db, err := sql.Open("sqlite", "file:"+path+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, Now: time.Now}
	if err := s.prepare(context.Background()); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	return s, nil
}

// Close releases the database.
func (s *Store) Close() error { return s.db.Close() }

// Tx runs fn in a transaction.
func (s *Store) Tx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Audit records a sensitive read or administrative action.
func (s *Store) Audit(ctx context.Context, conn, action, target string) error {
	return s.audit(ctx, s.db, conn, action, target)
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func (s *Store) audit(ctx context.Context, on execer, conn, action, target string) error {
	_, err := on.ExecContext(ctx, `INSERT INTO audit(at,conn,action,target) VALUES(?,?,?,?)`,
		s.Now().Unix(), conn, action, target)
	return err
}
