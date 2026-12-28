// Package store keeps everything Persona owns in one SQLite database.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"time"

	_ "modernc.org/sqlite"
)

// HistoryRetention is how long previous file versions are kept.
const HistoryRetention = 90 * 24 * time.Hour

const schema = `
CREATE TABLE IF NOT EXISTS meta(key TEXT PRIMARY KEY, value INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS nodes(
  path TEXT PRIMARY KEY, dir INTEGER NOT NULL, content TEXT NOT NULL DEFAULT '',
  rev INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE VIRTUAL TABLE IF NOT EXISTS fts USING fts5(path UNINDEXED, content, tokenize='trigram');
INSERT INTO fts(fts, rank) VALUES('secure-delete', 1);
CREATE TABLE IF NOT EXISTS versions(
  id INTEGER PRIMARY KEY AUTOINCREMENT, path TEXT NOT NULL, content TEXT NOT NULL,
  at INTEGER NOT NULL, conn TEXT NOT NULL, op TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS versions_path ON versions(path, id);
DROP TABLE IF EXISTS archived;
CREATE TABLE IF NOT EXISTS vault(
  name TEXT PRIMARY KEY, description TEXT NOT NULL, nonce BLOB NOT NULL, data BLOB NOT NULL,
  updated_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS audit(
  id INTEGER PRIMARY KEY AUTOINCREMENT, at INTEGER NOT NULL, conn TEXT NOT NULL,
  action TEXT NOT NULL, target TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS user(id INTEGER PRIMARY KEY CHECK(id=1), name TEXT NOT NULL, hash TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS tokens(
  id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, hash BLOB NOT NULL UNIQUE,
  created_at INTEGER NOT NULL, expires_at INTEGER NOT NULL, last_used INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS grants(
  token_id INTEGER PRIMARY KEY, client TEXT NOT NULL, refresh BLOB NOT NULL UNIQUE,
  access_until INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS devices(
  id INTEGER PRIMARY KEY AUTOINCREMENT, label TEXT NOT NULL, hash BLOB NOT NULL UNIQUE,
  created_at INTEGER NOT NULL, last_used INTEGER NOT NULL);
`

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
	for _, p := range []string{"busy_timeout(5000)", "journal_mode(WAL)", "synchronous(NORMAL)", "secure_delete(1)"} {
		q.Add("_pragma", p)
	}
	q.Set("_txlock", "immediate")
	db, err := sql.Open("sqlite", "file:"+path+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, Now: time.Now}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := s.seed(context.Background()); err != nil {
		db.Close()
		return nil, err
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
	_, err := s.db.ExecContext(ctx, `INSERT INTO audit(at,conn,action,target) VALUES(?,?,?,?)`,
		s.Now().Unix(), conn, action, target)
	return err
}
