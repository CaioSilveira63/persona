package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/CaioSilveira63/persona/internal/vpath"
)

// Move renames src to dst. Moving onto an existing folder moves src inside it.
func (s *Store) Move(ctx context.Context, tx Querier, src, dst, conn string) (string, error) {
	n, err := s.Stat(ctx, tx, src)
	if err != nil {
		return "", err
	}
	if src == "" {
		return "", errors.New("cannot move the root")
	}
	if d, err := s.Stat(ctx, tx, dst); err == nil {
		if !d.Dir {
			return "", fmt.Errorf("%s already exists", vpath.Show(dst))
		}
		dst = vpath.Join(dst, vpath.Base(src))
		if _, err := s.Stat(ctx, tx, dst); err == nil {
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
	if !n.Dir && n.Hash == "" && !vpath.IsFileName(dst) {
		return "", errors.New("notes must be named *.md")
	}
	if n.Hash != "" && !vpath.IsStored(dst) {
		return "", errors.New("only notes can be named *.md")
	}
	if parent := vpath.Parent(dst); parent != "" {
		if p, err := s.Stat(ctx, tx, parent); err != nil {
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
	nodes, err := s.subtree(ctx, tx, src)
	if err != nil {
		return "", err
	}
	for _, k := range nodes {
		to := dst + strings.TrimPrefix(k.Path, src)
		if _, err := vpath.Clean(to); err != nil {
			return "", err
		}
		if !k.Dir {
			if err := s.keepCurrent(ctx, tx, k, conn, "mv"); err != nil {
				return "", err
			}
		}
		rev, err := s.nextRev(ctx, tx)
		if err != nil {
			return "", err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE nodes SET path=?,rev=?,updated_at=? WHERE id=?`,
			to, rev, s.Now().Unix(), k.id); err != nil {
			return "", err
		}
	}
	return dst, nil
}
