package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

var errProjectFile = errors.New("project.json is changed with the project commands, not write or edit: see help project")

func staleError(path string, current int64) error {
	return fmt.Errorf("%s is at v%d, not the version you gave: read it again (cat) and retry with that version", vpath.Show(path), current)
}

// Write creates a file, or overwrites it when version matches the current one.
func (a *App) Write(ctx context.Context, path, content string, version int64, conn string) (string, error) {
	path, err := vpath.Clean(path)
	if err != nil {
		return "", err
	}
	rev, err := a.Save(ctx, path, content, version, conn)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("wrote %s (v%d)", vpath.Show(path), rev), nil
}

// Save is Write returning the new revision.
func (a *App) Save(ctx context.Context, path, content string, version int64, conn string) (rev int64, err error) {
	path, err = vpath.Clean(path)
	if err != nil {
		return 0, err
	}
	if vpath.IsProject(path) {
		return 0, errProjectFile
	}
	err = a.Store.Tx(ctx, func(tx *sql.Tx) error {
		n, err := a.Store.Get(ctx, tx, path)
		switch {
		case errors.Is(err, store.ErrNotFound):
			if version != 0 {
				return fmt.Errorf("%s no longer exists; see history, or write without version to create it", vpath.Show(path))
			}
		case err != nil:
			return err
		case n.Dir:
			return fmt.Errorf("%s is a folder", vpath.Show(path))
		case version == 0:
			return fmt.Errorf("%s already exists (v%d): read it first, then edit it or write with version", vpath.Show(path), n.Rev)
		case version != n.Rev:
			return staleError(path, n.Rev)
		}
		rev, err = a.Store.Put(ctx, tx, path, content, conn, "write")
		return err
	})
	return rev, err
}

// Edit replaces exact text in a file.
func (a *App) Edit(ctx context.Context, path, old, replacement string, all bool, version int64, conn string) (string, error) {
	path, err := vpath.Clean(path)
	if err != nil {
		return "", err
	}
	if vpath.IsProject(path) {
		return "", errProjectFile
	}
	if old == "" || old == replacement {
		return "", errors.New("old must be non-empty text that differs from new")
	}
	var out string
	err = a.Store.Tx(ctx, func(tx *sql.Tx) error {
		n, err := a.Store.Get(ctx, tx, path)
		if err != nil {
			return err
		}
		if n.Dir {
			return fmt.Errorf("%s is a folder", vpath.Show(path))
		}
		if version != 0 && version != n.Rev {
			return staleError(path, n.Rev)
		}
		count := strings.Count(n.Content, old)
		switch {
		case count == 0:
			return fmt.Errorf("old text not found in %s (v%d); read the file again and copy it exactly", vpath.Show(path), n.Rev)
		case count > 1 && !all:
			return fmt.Errorf("old text appears %d times; include more context or set all", count)
		}
		if len(n.Content)+count*(len(replacement)-len(old)) > store.MaxFile {
			return fmt.Errorf("file would exceed %d KB", store.MaxFile>>10)
		}
		rev, err := a.Store.Put(ctx, tx, path, strings.ReplaceAll(n.Content, old, replacement), conn, "edit")
		out = fmt.Sprintf("edited %s: %d replacement(s) (v%d)", vpath.Show(path), count, rev)
		return err
	})
	if err != nil {
		return "", err
	}
	return out, nil
}
