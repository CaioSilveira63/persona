package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// HistoryRetention is how long previous file versions are kept.
const HistoryRetention = 90 * 24 * time.Hour

// Version is the content a file had before a change.
type Version struct {
	ID      int64
	Path    string
	Content string
	Hash    string // of a stored file, which has no Content
	At      time.Time
	Conn    string
	Op      string
}

func (s *Store) dropOldVersions(ctx context.Context, tx Querier) error {
	old := s.Now().Add(-HistoryRetention).Unix()
	_, err := tx.ExecContext(ctx, `DELETE FROM version_files WHERE version IN (SELECT id FROM versions WHERE at<?1);
		DELETE FROM versions WHERE at<?1`, old)
	return err
}

func (s *Store) keep(ctx context.Context, tx Querier, path, content, conn, op string) error {
	if err := s.dropOldVersions(ctx, tx); err != nil {
		return err
	}
	if s.Redact != nil {
		var err error
		if content, err = s.Redact(ctx, tx, content); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO versions(path,content,at,conn,op) VALUES(?,?,?,?,?)`,
		path, content, s.Now().Unix(), conn, op)
	return err
}

// keepCurrent keeps the stored content of a file about to move or go away.
func (s *Store) keepCurrent(ctx context.Context, tx Querier, n Node, conn, op string) error {
	if n.Hash != "" {
		if err := s.keep(ctx, tx, n.Path, "", conn, op); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO version_files VALUES(last_insert_rowid(),?)`, n.Hash)
		return err
	}
	var content string
	if err := tx.QueryRowContext(ctx, `SELECT content FROM files WHERE id=?`, n.id).Scan(&content); err != nil {
		return err
	}
	return s.keep(ctx, tx, n.Path, content, conn, op)
}

// Scrub replaces value in every kept version.
func (s *Store) Scrub(ctx context.Context, tx Querier, value, replacement string) error {
	_, err := tx.ExecContext(ctx, `UPDATE versions SET content=replace(content,?,?) WHERE instr(content,?)>0`,
		value, replacement, value)
	return err
}

// History lists the newest versions under path ("" for everything), without content.
func (s *Store) History(ctx context.Context, tx Querier, path string, limit int) ([]Version, error) {
	lo, hi := below(path)
	rows, err := tx.QueryContext(ctx, `SELECT id,path,at,conn,op FROM versions
		WHERE (path=? OR (path>=? AND path<?)) AND at>=? ORDER BY id DESC LIMIT ?`,
		path, lo, hi, s.Now().Add(-HistoryRetention).Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Version
	for rows.Next() {
		var v Version
		var at int64
		if err := rows.Scan(&v.ID, &v.Path, &at, &v.Conn, &v.Op); err != nil {
			return nil, err
		}
		v.At = time.Unix(at, 0).UTC()
		out = append(out, v)
	}
	return out, rows.Err()
}

// Version returns one kept version with its content.
func (s *Store) Version(ctx context.Context, tx Querier, id int64) (Version, error) {
	v := Version{ID: id}
	var at int64
	err := tx.QueryRowContext(ctx, `SELECT v.path,v.content,v.at,v.conn,v.op,coalesce(f.hash,'')
		FROM versions v LEFT JOIN version_files f ON f.version=v.id WHERE v.id=? AND v.at>=?`,
		id, s.Now().Add(-HistoryRetention).Unix()).Scan(&v.Path, &v.Content, &at, &v.Conn, &v.Op, &v.Hash)
	if errors.Is(err, sql.ErrNoRows) {
		return v, fmt.Errorf("version %d: %w", id, ErrNotFound)
	}
	v.At = time.Unix(at, 0).UTC()
	return v, err
}
