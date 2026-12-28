package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CaioSilveira63/persona/internal/vpath"
)

// MaxFile bounds one file.
const MaxFile = 256 << 10

// maxNodes bounds the tree, so a runaway agent cannot fill the disk.
const maxNodes = 20000

// maxTree bounds all file content together, and so the export.
const maxTree = 64 << 20

// ErrNotFound is returned for a missing path.
var ErrNotFound = errors.New("not found")

// Node is a folder or a file. Content is loaded only by Get.
type Node struct {
	Path    string
	Dir     bool
	Size    int
	Rev     int64
	Updated time.Time
	Content string
}

// Querier is satisfied by *sql.Tx.
type Querier = *sql.Tx

// Get returns one node with its content.
func (s *Store) Get(ctx context.Context, tx Querier, path string) (Node, error) {
	if path == "" {
		return Node{Dir: true}, nil
	}
	n := Node{Path: path}
	var at int64
	err := tx.QueryRowContext(ctx, `SELECT dir,content,rev,updated_at FROM nodes WHERE path=?`, path).
		Scan(&n.Dir, &n.Content, &n.Rev, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return n, fmt.Errorf("%s: %w", vpath.Show(path), ErrNotFound)
	}
	n.Size, n.Updated = len(n.Content), time.Unix(at, 0).UTC()
	return n, err
}

// below returns the half-open key range holding every descendant of dir.
func below(dir string) (string, string) {
	if dir == "" {
		return "", "\U0010FFFF"
	}
	return dir + "/", dir + "0" // '0' is the byte after '/'
}

// Walk lists every descendant of dir ordered by path, without content.
func (s *Store) Walk(ctx context.Context, tx Querier, dir string) ([]Node, error) {
	lo, hi := below(dir)
	rows, err := tx.QueryContext(ctx,
		`SELECT path,dir,length(CAST(content AS BLOB)),rev,updated_at FROM nodes WHERE path>=? AND path<? ORDER BY path`, lo, hi)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Node
	for rows.Next() {
		var n Node
		var at int64
		if err := rows.Scan(&n.Path, &n.Dir, &n.Size, &n.Rev, &at); err != nil {
			return nil, err
		}
		n.Updated = time.Unix(at, 0).UTC()
		out = append(out, n)
	}
	return out, rows.Err()
}

// Children lists the direct entries of dir.
func (s *Store) Children(ctx context.Context, tx Querier, dir string) ([]Node, error) {
	all, err := s.Walk(ctx, tx, dir)
	var out []Node
	for _, n := range all {
		if vpath.Parent(n.Path) == dir {
			out = append(out, n)
		}
	}
	return out, err
}

func (s *Store) nextRev(ctx context.Context, tx Querier) (int64, error) {
	var rev int64
	err := tx.QueryRowContext(ctx,
		`INSERT INTO meta VALUES('rev',1) ON CONFLICT(key) DO UPDATE SET value=value+1 RETURNING value`).Scan(&rev)
	return rev, err
}

// Mkdir creates a folder. With parents, missing ancestors are created and an
// existing folder is not an error.
func (s *Store) Mkdir(ctx context.Context, tx Querier, path string, parents bool) error {
	n, err := s.Get(ctx, tx, path)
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
		} else if p, err := s.Get(ctx, tx, parent); err != nil {
			return err
		} else if !p.Dir {
			return fmt.Errorf("%s is a file", vpath.Show(parent))
		}
	}
	return s.insert(ctx, tx, path, true, "")
}

func (s *Store) insert(ctx context.Context, tx Querier, path string, dir bool, content string) error {
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM nodes`).Scan(&count); err != nil {
		return err
	}
	if count >= maxNodes {
		return errors.New("the tree is full")
	}
	rev, err := s.nextRev(ctx, tx)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO nodes VALUES(?,?,?,?,?)`, path, dir, content, rev, s.Now().Unix())
	if err == nil && !dir {
		_, err = tx.ExecContext(ctx, `INSERT INTO fts(path,content) VALUES(?,?)`, path, content)
	}
	return err
}

// Put creates or replaces a file, keeping the previous version, and returns the
// new revision. Callers check revisions inside the same transaction.
func (s *Store) Put(ctx context.Context, tx Querier, path, content, conn, op string) (int64, error) {
	if !vpath.IsFileName(path) {
		return 0, fmt.Errorf("%s: files must be named *.md", vpath.Show(path))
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
	var total int
	if err := tx.QueryRowContext(ctx, `SELECT coalesce(sum(length(CAST(content AS BLOB))),0) FROM nodes WHERE path<>?`,
		path).Scan(&total); err != nil {
		return 0, err
	}
	if total+len(content) > maxTree {
		return 0, fmt.Errorf("the tree is full (max %d MB)", maxTree>>20)
	}
	old, err := s.Get(ctx, tx, path)
	switch {
	case errors.Is(err, ErrNotFound):
		if parent := vpath.Parent(path); parent != "" {
			if err := s.Mkdir(ctx, tx, parent, true); err != nil {
				return 0, err
			}
		}
		if err := s.insert(ctx, tx, path, false, content); err != nil {
			return 0, err
		}
		// A new file has no previous version, so its author is recorded here.
		if _, err := tx.ExecContext(ctx, `INSERT INTO audit(at,conn,action,target) VALUES(?,?,?,?)`,
			s.Now().Unix(), conn, "file.create", path); err != nil {
			return 0, err
		}
	case err != nil:
		return 0, err
	case old.Dir:
		return 0, fmt.Errorf("%s is a folder", vpath.Show(path))
	case old.Content == content:
		return old.Rev, nil
	default:
		if err := s.keep(ctx, tx, path, old.Content, conn, op); err != nil {
			return 0, err
		}
		rev, err := s.nextRev(ctx, tx)
		if err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE nodes SET content=?,rev=?,updated_at=? WHERE path=?`,
			content, rev, s.Now().Unix(), path); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE fts SET content=? WHERE path=?`, content, path); err != nil {
			return 0, err
		}
	}
	n, err := s.Get(ctx, tx, path)
	return n.Rev, err
}

func (s *Store) drop(ctx context.Context, tx Querier, path string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM fts WHERE path=?`, path); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM nodes WHERE path=?`, path)
	return err
}

// Remove deletes a file, or a folder and its contents when recursive.
func (s *Store) Remove(ctx context.Context, tx Querier, path, conn string, recursive bool) error {
	if path == "" {
		return errors.New("cannot remove the root")
	}
	n, err := s.Get(ctx, tx, path)
	if err != nil {
		return err
	}
	targets := []Node{n}
	if n.Dir {
		kids, err := s.Walk(ctx, tx, path)
		if err != nil {
			return err
		}
		if len(kids) > 0 && !recursive {
			return fmt.Errorf("%s is not empty; use rm -r", vpath.Show(path))
		}
		targets = append(targets, kids...)
	}
	for _, t := range targets {
		if !t.Dir {
			full, err := s.Get(ctx, tx, t.Path)
			if err != nil {
				return err
			}
			if err := s.keep(ctx, tx, t.Path, full.Content, conn, "rm"); err != nil {
				return err
			}
		}
		if err := s.drop(ctx, tx, t.Path); err != nil {
			return err
		}
	}
	return err
}

// Move renames src to dst. Moving onto an existing folder moves src inside it.
func (s *Store) Move(ctx context.Context, tx Querier, src, dst, conn string) (string, error) {
	n, err := s.Get(ctx, tx, src)
	if err != nil {
		return "", err
	}
	if src == "" {
		return "", errors.New("cannot move the root")
	}
	if d, err := s.Get(ctx, tx, dst); err == nil {
		if !d.Dir {
			return "", fmt.Errorf("%s already exists", vpath.Show(dst))
		}
		dst = vpath.Join(dst, vpath.Base(src))
		if _, err := s.Get(ctx, tx, dst); err == nil {
			return "", fmt.Errorf("%s already exists", vpath.Show(dst))
		}
	}
	if _, err := vpath.Clean(dst); err != nil {
		return "", err
	}
	if dst == src || strings.HasPrefix(dst, src+"/") {
		return "", errors.New("cannot move a folder into itself")
	}
	if n.Dir && (strings.HasSuffix(dst, ".md") || vpath.IsProject(dst)) {
		return "", errors.New("folder names cannot end in .md or be project.json")
	}
	if !n.Dir && vpath.IsProject(src) != vpath.IsProject(dst) {
		return "", errors.New("project.json keeps its name, and no other file can take it")
	}
	if !n.Dir && !vpath.IsFileName(dst) {
		return "", errors.New("files must be named *.md")
	}
	if parent := vpath.Parent(dst); parent != "" {
		if p, err := s.Get(ctx, tx, parent); err != nil {
			return "", fmt.Errorf("%w (create it with mkdir -p)", err)
		} else if !p.Dir {
			return "", fmt.Errorf("%s is a file", vpath.Show(parent))
		}
	}
	if s.Guard != nil {
		if err := s.Guard(ctx, tx, dst); err != nil {
			return "", err
		}
	}
	nodes := []Node{n}
	if n.Dir {
		kids, err := s.Walk(ctx, tx, src)
		if err != nil {
			return "", err
		}
		nodes = append(nodes, kids...)
	}
	for _, k := range nodes {
		to := dst + strings.TrimPrefix(k.Path, src)
		if _, err := vpath.Clean(to); err != nil {
			return "", err
		}
		rev, err := s.nextRev(ctx, tx)
		if err != nil {
			return "", err
		}
		if !k.Dir {
			full, err := s.Get(ctx, tx, k.Path)
			if err != nil {
				return "", err
			}
			if err := s.keep(ctx, tx, k.Path, full.Content, conn, "mv"); err != nil {
				return "", err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE fts SET path=? WHERE path=?`, to, k.Path); err != nil {
				return "", err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE nodes SET path=?,rev=?,updated_at=? WHERE path=?`,
			to, rev, s.Now().Unix(), k.Path); err != nil {
			return "", err
		}
	}
	return dst, err
}
