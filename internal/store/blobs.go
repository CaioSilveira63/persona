package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/CaioSilveira63/persona/internal/vpath"
)

// Blob is the content of a file that is not a note. Its bytes are in a bucket.
type Blob struct {
	Hash, Type, Bucket string
	Size               int64
}

// PutBlob creates or replaces a file whose bytes are already in the bucket.
func (s *Store) PutBlob(ctx context.Context, tx Querier, path string, b Blob, conn, op string) (int64, error) {
	if path == "" || vpath.IsFileName(path) || !vpath.IsStored(path) {
		return 0, fmt.Errorf("%s: that name is for notes and projects", vpath.Show(path))
	}
	if s.Guard != nil {
		if err := s.Guard(ctx, tx, path); err != nil {
			return 0, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO blobs VALUES(?,?,?,?)`, b.Hash, b.Size, b.Type, b.Bucket); err != nil {
		return 0, err
	}
	old, err := s.Stat(ctx, tx, path)
	switch {
	case errors.Is(err, ErrNotFound):
		return s.create(ctx, tx, path, "", &b, conn)
	case err != nil:
		return 0, err
	case old.Dir:
		return 0, fmt.Errorf("%s is a folder", vpath.Show(path))
	case old.Hash == b.Hash:
		return old.Rev, nil
	}
	if err := s.keepCurrent(ctx, tx, old, conn, op); err != nil {
		return 0, err
	}
	rev, err := s.nextRev(ctx, tx)
	if err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE nodes SET size=?,hash=?,rev=?,updated_at=? WHERE id=?`,
		b.Size, b.Hash, rev, s.Now().Unix(), old.id)
	return rev, err
}

// Blob describes stored bytes.
func (s *Store) Blob(ctx context.Context, tx Querier, hash string) (Blob, error) {
	b := Blob{Hash: hash}
	err := tx.QueryRowContext(ctx, `SELECT size,type,bucket FROM blobs WHERE hash=?`, hash).Scan(&b.Size, &b.Type, &b.Bucket)
	if errors.Is(err, sql.ErrNoRows) {
		err = fmt.Errorf("file content: %w", ErrNotFound)
	}
	return b, err
}

// Blobs lists all stored bytes, those of kept versions included.
func (s *Store) Blobs(ctx context.Context, tx Querier) ([]Blob, error) {
	rows, err := tx.QueryContext(ctx, `SELECT hash,size,type,bucket FROM blobs ORDER BY hash`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Blob
	for rows.Next() {
		var b Blob
		if err := rows.Scan(&b.Hash, &b.Size, &b.Type, &b.Bucket); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// BlobSpace is what the stored bytes take, those of kept versions included.
func (s *Store) BlobSpace(ctx context.Context, tx Querier) (n int64, err error) {
	err = tx.QueryRowContext(ctx, `SELECT coalesce(sum(size),0) FROM blobs`).Scan(&n)
	return n, err
}

// ForgetBlobs drops the records of bytes no file or kept version uses.
func (s *Store) ForgetBlobs(ctx context.Context, tx Querier) error {
	if err := s.dropOldVersions(ctx, tx); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM blobs WHERE hash NOT IN (SELECT hash FROM nodes)
		AND hash NOT IN (SELECT hash FROM version_files)`)
	return err
}
