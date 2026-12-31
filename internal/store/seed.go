package store

import (
	"context"
	"database/sql"
)

const rootGuide = `# Persona

The user's context, shared by every agent they use. A plain file system: organize it with folders.

## Rules
- Before writing, search (grep) and update the existing entry instead of duplicating it.
- Keep texts concise. Store facts, not documentation.
- Date what can go stale (YYYY-MM-DD).
- Consult /personal/ for who the user is and their preferences.
- A folder's index.md is its rule book; any other .md name holds one subject.
- Describe each stored file (image, PDF) in a note, linked as ![what it shows](/path.png) or [title](/path.pdf): search reads notes, not files.
- Secrets go only in the vault (vault set <name> -d '<description>'). Files refer to an entry as vault:<name>; never write the value into a file.
`

func (s *Store) seed(ctx context.Context, tx *sql.Tx) error {
	if err := s.Mkdir(ctx, tx, "personal", true); err != nil {
		return err
	}
	_, err := s.Put(ctx, tx, "index.md", rootGuide, "server", "write")
	return err
}
