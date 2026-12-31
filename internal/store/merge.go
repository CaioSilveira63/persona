package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/CaioSilveira63/persona/internal/vpath"
)

// Merge replaces the chosen parts with those of another database of the same
// schema, all or nothing. The other parts stay as they are. The bytes of files
// must already be in the bucket.
func (s *Store) Merge(ctx context.Context, file string, parts Parts, conn string) error {
	if _, err := s.db.ExecContext(ctx, `ATTACH ? AS b`, file); err != nil {
		return err
	}
	err := s.Tx(ctx, func(tx *sql.Tx) error {
		if parts.Notes || parts.Files {
			if err := s.mergeTree(ctx, tx, parts); err != nil {
				return err
			}
		}
		if parts.Vault {
			if _, err := tx.ExecContext(ctx, `DELETE FROM main.vault; INSERT INTO main.vault SELECT * FROM b.vault`); err != nil {
				return err
			}
		}
		return s.audit(ctx, tx, conn, "backup.restore", "")
	})
	_, detached := s.db.ExecContext(context.WithoutCancel(ctx), `DETACH b`)
	return errors.Join(err, detached)
}

func (s *Store) mergeTree(ctx context.Context, tx *sql.Tx, parts Parts) error {
	drop, node, version := "", "0", "0"
	if parts.Notes {
		drop += dropNotes
		node += " OR hash=''"
		version += " OR id NOT IN (SELECT version FROM b.version_files)"
	}
	if parts.Files {
		drop += dropFiles
		node += " OR hash<>''"
		version += " OR id IN (SELECT version FROM b.version_files)"
	}
	if parts.Notes {
		drop += `DELETE FROM nodes WHERE dir;` // those still needed come back below
	}
	if _, err := tx.ExecContext(ctx, drop); err != nil {
		return err
	}
	var clash string
	err := tx.QueryRowContext(ctx, `SELECT o.path FROM main.nodes o JOIN
		(SELECT path,dir FROM b.nodes WHERE CASE WHEN dir THEN ? ELSE `+node+` END) n ON n.path=o.path
		WHERE NOT (o.dir AND n.dir) LIMIT 1`, parts.Notes).Scan(&clash)
	if err == nil {
		return fmt.Errorf("%s is a file on one side and a folder or another file on the other; restore notes and files together", vpath.Show(clash))
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// Ids and revisions continue after the current ones: they must never repeat.
	var ids, versions, rev int64
	if err := tx.QueryRowContext(ctx, `SELECT (SELECT coalesce(max(id),0) FROM main.nodes),
		coalesce((SELECT seq FROM main.sqlite_sequence WHERE name='versions'),0),
		coalesce((SELECT value FROM main.meta WHERE key='rev'),0)`).Scan(&ids, &versions, &rev); err != nil {
		return err
	}
	steps := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO main.nodes(id,path,dir,size,rev,updated_at,hash)
			SELECT id+?,path,dir,size,rev+?,updated_at,hash FROM b.nodes WHERE NOT dir AND (` + node + `)`, []any{ids, rev}},
		{`INSERT INTO main.files SELECT f.id+?,f.content FROM b.files f WHERE ?`, []any{ids, parts.Notes}},
		{`INSERT INTO main.versions(id,path,at,conn,op,content)
			SELECT id+?,path,at,conn,op,content FROM b.versions WHERE ` + version, []any{versions}},
		{`INSERT INTO main.version_files SELECT version+?,hash FROM b.version_files WHERE ?`, []any{versions, parts.Files}},
		{`INSERT OR IGNORE INTO main.blobs SELECT * FROM b.blobs WHERE ?`, []any{parts.Files}},
		{`INSERT OR REPLACE INTO main.meta VALUES('rev',1+?+coalesce((SELECT value FROM b.meta WHERE key='rev'),0))`, []any{rev}},
	}
	if parts.Notes {
		steps = append(steps, struct {
			query string
			args  []any
		}{`INSERT INTO main.nodes(path,dir,size,rev,updated_at)
			SELECT path,1,0,rev+?,updated_at FROM b.nodes WHERE dir AND path NOT IN (SELECT path FROM main.nodes)`, []any{rev}})
	}
	for _, step := range steps {
		if _, err := tx.ExecContext(ctx, step.query, step.args...); err != nil {
			return err
		}
	}
	return s.addParents(ctx, tx)
}

// addParents creates the folders a file needs and does not have.
func (s *Store) addParents(ctx context.Context, tx *sql.Tx) error {
	all, err := s.Walk(ctx, tx, "")
	if err != nil {
		return err
	}
	folders := map[string]bool{"": true}
	for _, n := range all {
		if n.Dir {
			folders[n.Path] = true
		}
	}
	for _, n := range all {
		if dir := vpath.Parent(n.Path); !folders[dir] {
			if err := s.Mkdir(ctx, tx, dir, true); err != nil {
				return err
			}
			folders[dir] = true
		}
	}
	return nil
}
