package store

import (
	"context"
	"database/sql"
	"errors"
)

const rootGuide = `# Persona

The user's context, shared by every agent they use. A plain file system: organize it with folders.

## Rules
- Before writing, search (grep) and update the existing entry instead of duplicating it.
- Keep texts concise. Store facts, not documentation.
- Date what can go stale (YYYY-MM-DD).
- Consult /personal/ for who the user is and their preferences.
- A folder's index.md is its rule book; any other .md name holds one subject.
- Secrets go only in the vault (vault set <name> -d '<description>'). Files refer to an entry as vault:<name>; never write the value into a file.
`

func (s *Store) seed(ctx context.Context) error {
	return s.Tx(ctx, func(tx *sql.Tx) error {
		var v int
		err := tx.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='seeded'`).Scan(&v)
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO meta VALUES('seeded',1)`); err != nil {
			return err
		}
		if err := s.Mkdir(ctx, tx, "personal", true); err != nil {
			return err
		}
		_, err = s.Put(ctx, tx, "index.md", rootGuide, "server", "write")
		return err
	})
}
