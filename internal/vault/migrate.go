package vault

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
)

var oldReference = regexp.MustCompile(`vault:[A-Za-z0-9._-]+/[A-Za-z0-9._-]+`)

// migrate turns the entries of the former per-project table, "project/name",
// into "project-name" and rewrites the references in files. It does nothing once
// that table is gone, so it can be removed after every database has run it.
func (v *Vault) migrate(ctx context.Context) error {
	return v.db.Tx(ctx, func(tx *sql.Tx) error {
		var found int
		err := tx.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name='secrets'`).Scan(&found)
		if err != nil || found == 0 {
			return err
		}
		renamed, err := v.migrateEntries(ctx, tx)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DROP TABLE secrets`); err != nil {
			return err
		}
		return v.migrateReferences(ctx, tx, renamed)
	})
}

type oldEntry struct {
	project, name string
	nonce, data   []byte
	updated       int64
}

// migrateEntries re-encrypts each value, as the name is bound to it.
func (v *Vault) migrateEntries(ctx context.Context, tx *sql.Tx) (map[string]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT project,name,nonce,data,updated_at FROM secrets ORDER BY project,name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []oldEntry
	for rows.Next() {
		var e oldEntry
		if err := rows.Scan(&e.project, &e.name, &e.nonce, &e.data, &e.updated); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	renamed, taken := map[string]string{}, map[string]bool{}
	for _, e := range entries {
		old := e.project + "/" + e.name
		value, err := v.aead.Open(nil, e.nonce, e.data, []byte(old))
		if err != nil {
			return nil, err
		}
		name := e.project + "-" + e.name
		for taken[name] {
			name += "-2"
		}
		taken[name], renamed[Prefix+old] = true, Prefix+name
		nonce, data, err := v.seal(name, string(value))
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO vault VALUES(?,?,?,?,?)`, name, old, nonce, data, e.updated)
		if err != nil {
			return nil, err
		}
	}
	return renamed, nil
}

func (v *Vault) migrateReferences(ctx context.Context, tx *sql.Tx, renamed map[string]string) error {
	nodes, err := v.db.Walk(ctx, tx, "")
	if err != nil {
		return err
	}
	for _, n := range nodes {
		if n.Dir {
			continue
		}
		full, err := v.db.Get(ctx, tx, n.Path)
		if err != nil {
			return err
		}
		content := oldReference.ReplaceAllStringFunc(full.Content, func(match string) string {
			// A sentence may end right after the reference.
			ref := strings.TrimRight(match, ".")
			if to, ok := renamed[ref]; ok {
				return to + match[len(ref):]
			}
			return match
		})
		if content == full.Content {
			continue
		}
		if _, err := v.db.Put(ctx, tx, n.Path, content, "server", "edit"); err != nil {
			return err
		}
	}
	return nil
}
