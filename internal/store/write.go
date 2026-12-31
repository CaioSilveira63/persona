package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/CaioSilveira63/persona/internal/vpath"
)

// MaxFile bounds one file.
const MaxFile = 256 << 10

// maxNodes bounds the tree, so a runaway agent cannot fill the disk.
const maxNodes = 20000

// maxTree bounds the text of all notes together.
const maxTree = 64 << 20

func (s *Store) nextRev(ctx context.Context, tx Querier) (int64, error) {
	var rev int64
	err := tx.QueryRowContext(ctx,
		`INSERT INTO meta VALUES('rev',1) ON CONFLICT(key) DO UPDATE SET value=value+1 RETURNING value`).Scan(&rev)
	return rev, err
}

// Mkdir creates a folder. With parents, missing ancestors are created and an
// existing folder is not an error.
func (s *Store) Mkdir(ctx context.Context, tx Querier, path string, parents bool) error {
	n, err := s.Stat(ctx, tx, path)
	if err == nil {
		if n.Dir && parents {
			return nil
		}
		return fmt.Errorf("%s already exists", vpath.Show(path))
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	if strings.HasSuffix(path, ".md") || vpath.IsProject(path) {
		return fmt.Errorf("%s: folder names cannot end in .md or be project.json", vpath.Show(path))
	}
	if parent := vpath.Parent(path); parent != "" {
		if parents {
			if err := s.Mkdir(ctx, tx, parent, true); err != nil {
				return err
			}
		} else if p, err := s.Stat(ctx, tx, parent); err != nil {
			return err
		} else if !p.Dir {
			return fmt.Errorf("%s is a file", vpath.Show(parent))
		}
	}
	_, err = s.insert(ctx, tx, path, true, "", nil)
	return err
}

func (s *Store) insert(ctx context.Context, tx Querier, path string, dir bool, content string, blob *Blob) (int64, error) {
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM nodes`).Scan(&count); err != nil {
		return 0, err
	}
	if count >= maxNodes {
		return 0, errors.New("the tree is full")
	}
	rev, err := s.nextRev(ctx, tx)
	if err != nil {
		return 0, err
	}
	size, hash := int64(len(content)), ""
	if blob != nil {
		size, hash = blob.Size, blob.Hash
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO nodes(path,dir,size,rev,updated_at,hash) VALUES(?,?,?,?,?,?)`,
		path, dir, size, rev, s.Now().Unix(), hash)
	if err != nil || dir || blob != nil {
		return rev, err
	}
	id, err := res.LastInsertId()
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO files VALUES(?,?)`, id, content)
	}
	return rev, err
}

// Put creates or replaces a file, keeping the previous version, and returns the
// new revision. Callers check revisions inside the same transaction.
func (s *Store) Put(ctx context.Context, tx Querier, path, content, conn, op string) (int64, error) {
	if !vpath.IsFileName(path) {
		return 0, fmt.Errorf("%s: notes must be named *.md", vpath.Show(path))
	}
	if len(content) > MaxFile {
		return 0, fmt.Errorf("file too large (max %d KB); split it", MaxFile>>10)
	}
	if !utf8.ValidString(content) || strings.ContainsRune(content, 0) {
		return 0, errors.New("content must be UTF-8 text")
	}
	if s.Guard != nil {
		if err := s.Guard(ctx, tx, path+"\n"+content); err != nil {
			return 0, err
		}
	}
	old, err := s.Get(ctx, tx, path)
	missing := errors.Is(err, ErrNotFound)
	switch {
	case err != nil && !missing:
		return 0, err
	case old.Dir:
		return 0, fmt.Errorf("%s is a folder", vpath.Show(path))
	case !missing && old.Content == content:
		return old.Rev, nil
	}
	var total int
	if err := tx.QueryRowContext(ctx, `SELECT coalesce(sum(size),0) FROM nodes WHERE hash=''`).Scan(&total); err != nil {
		return 0, err
	}
	if total-old.Size+len(content) > maxTree {
		return 0, fmt.Errorf("the tree is full (max %d MB)", maxTree>>20)
	}
	if missing {
		return s.create(ctx, tx, path, content, nil, conn)
	}
	if err := s.keep(ctx, tx, path, old.Content, conn, op); err != nil {
		return 0, err
	}
	rev, err := s.nextRev(ctx, tx)
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE nodes SET size=?,rev=?,updated_at=? WHERE id=?`,
		len(content), rev, s.Now().Unix(), old.id); err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE files SET content=? WHERE id=?`, content, old.id)
	return rev, err
}

func (s *Store) create(ctx context.Context, tx Querier, path, content string, blob *Blob, conn string) (int64, error) {
	if parent := vpath.Parent(path); parent != "" {
		if err := s.Mkdir(ctx, tx, parent, true); err != nil {
			return 0, err
		}
	}
	rev, err := s.insert(ctx, tx, path, false, content, blob)
	if err != nil {
		return 0, err
	}
	// A new file has no previous version, so its author is recorded here.
	return rev, s.audit(ctx, tx, conn, "file.create", path)
}

// Remove deletes a file, or a folder and its contents when recursive.
func (s *Store) Remove(ctx context.Context, tx Querier, path, conn string, recursive bool) error {
	if path == "" {
		return errors.New("cannot remove the root")
	}
	nodes, err := s.subtree(ctx, tx, path)
	if err != nil {
		return err
	}
	if len(nodes) > 1 && !recursive {
		return fmt.Errorf("%s is not empty; use rm -r", vpath.Show(path))
	}
	for _, n := range nodes {
		if !n.Dir {
			if err := s.keepCurrent(ctx, tx, n, conn, "rm"); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM files WHERE id=?`, n.id); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM nodes WHERE id=?`, n.id); err != nil {
			return err
		}
	}
	_, err = s.nextRev(ctx, tx)
	return err
}

// subtree is the node at path followed by everything below it.
func (s *Store) subtree(ctx context.Context, tx Querier, path string) ([]Node, error) {
	n, err := s.Stat(ctx, tx, path)
	if err != nil || !n.Dir {
		return []Node{n}, err
	}
	kids, err := s.Walk(ctx, tx, path)
	return append([]Node{n}, kids...), err
}
