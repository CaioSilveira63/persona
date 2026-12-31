package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/CaioSilveira63/persona/internal/vpath"
)

// ErrNotFound is returned for a missing path.
var ErrNotFound = errors.New("not found")

// Node is a folder or a file. Only Get and the functions that visit files load
// Content.
type Node struct {
	id      int64
	Path    string
	Dir     bool
	Size    int
	Rev     int64
	Updated time.Time
	Hash    string // of a stored file; empty for notes, projects and folders
	Content string
}

// Querier is satisfied by *sql.Tx.
type Querier = *sql.Tx

const (
	nodeColumns = `n.id,n.path,n.dir,n.size,n.rev,n.updated_at,n.hash`
	withContent = nodeColumns + `,coalesce(f.content,'') FROM nodes n LEFT JOIN files f ON f.id=n.id`
)

// scan reads nodeColumns, then whatever extra holds.
func (n *Node) scan(row interface{ Scan(...any) error }, extra ...any) error {
	var at int64
	err := row.Scan(append([]any{&n.id, &n.Path, &n.Dir, &n.Size, &n.Rev, &at, &n.Hash}, extra...)...)
	n.Updated = time.Unix(at, 0).UTC()
	return err
}

// Get returns one node with its content, which a stored file does not have.
func (s *Store) Get(ctx context.Context, tx Querier, path string) (Node, error) {
	if path == "" {
		return Node{Dir: true}, nil
	}
	return get(path, tx.QueryRowContext(ctx, `SELECT `+withContent+` WHERE n.path=?`, path), true)
}

// Stat is Get without the content.
func (s *Store) Stat(ctx context.Context, tx Querier, path string) (Node, error) {
	if path == "" {
		return Node{Dir: true}, nil
	}
	return get(path, tx.QueryRowContext(ctx, `SELECT `+nodeColumns+` FROM nodes n WHERE n.path=?`, path), false)
}

func get(path string, row *sql.Row, content bool) (Node, error) {
	var n Node
	var extra []any
	if content {
		extra = []any{&n.Content}
	}
	err := n.scan(row, extra...)
	if errors.Is(err, sql.ErrNoRows) {
		return Node{Path: path}, fmt.Errorf("%s: %w", vpath.Show(path), ErrNotFound)
	}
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
	return list(tx.QueryContext(ctx,
		`SELECT `+nodeColumns+` FROM nodes n WHERE n.path>=? AND n.path<? ORDER BY n.path`, lo, hi))
}

// Children lists the direct entries of dir.
func (s *Store) Children(ctx context.Context, tx Querier, dir string) ([]Node, error) {
	lo, hi := below(dir)
	return list(tx.QueryContext(ctx, `SELECT `+nodeColumns+` FROM nodes n
		WHERE n.path>=? AND n.path<? AND instr(substr(n.path,?),'/')=0 ORDER BY n.path`,
		lo, hi, utf8.RuneCountInString(lo)+1))
}

func list(rows *sql.Rows, err error) ([]Node, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Node
	for rows.Next() {
		var n Node
		if err := n.scan(rows); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// Files visits every note and project file under dir with its content, ordered by path. fn must
// not write.
func (s *Store) Files(ctx context.Context, tx Querier, dir string, fn func(Node) error) error {
	lo, hi := below(dir)
	return visit(fn)(tx.QueryContext(ctx,
		`SELECT `+withContent+` WHERE n.path>=? AND n.path<? AND NOT n.dir AND n.hash='' ORDER BY n.path`, lo, hi))
}

// Projects visits every project file at or below dir, last changed first.
func (s *Store) Projects(ctx context.Context, tx Querier, dir string, fn func(Node) error) error {
	lo, hi := below(dir)
	return visit(fn)(tx.QueryContext(ctx, `SELECT `+withContent+`
		WHERE n.path>=? AND n.path<? AND NOT n.dir AND substr('/'||n.path,?)=? ORDER BY n.rev DESC`,
		lo, hi, -len("/"+vpath.ProjectFile), "/"+vpath.ProjectFile))
}

func visit(fn func(Node) error) func(*sql.Rows, error) error {
	return func(rows *sql.Rows, err error) error {
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var n Node
			if err := n.scan(rows, &n.Content); err != nil {
				return err
			}
			if err := fn(n); err != nil {
				return err
			}
		}
		return rows.Err()
	}
}

// Revision changes with every change to the tree.
func (s *Store) Revision(ctx context.Context, tx Querier) (rev int64, err error) {
	err = tx.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='rev'`).Scan(&rev)
	return rev, err
}
