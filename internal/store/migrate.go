package store

import (
	"context"
	"database/sql"
)

// Databases from before schema 1 kept each content inside its tree row and
// again inside a search index. setAside renames those tables and bringBack
// copies them into the current ones; both run in one transaction.

func setAside(ctx context.Context, tx *sql.Tx) (found bool, err error) {
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE name='nodes')`).Scan(&found); err != nil || !found {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `
		DROP TABLE fts;
		DROP INDEX IF EXISTS versions_path;
		ALTER TABLE nodes RENAME TO old_nodes;
		ALTER TABLE versions RENAME TO old_versions;`)
	return true, err
}

func bringBack(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO nodes(path,dir,size,rev,updated_at)
			SELECT path,dir,octet_length(content),rev,updated_at FROM old_nodes ORDER BY path;
		INSERT INTO files(id,content)
			SELECT n.id,o.content FROM nodes n JOIN old_nodes o ON o.path=n.path WHERE NOT n.dir ORDER BY n.id;
		INSERT INTO versions(id,path,at,conn,op,content)
			SELECT id,path,at,conn,op,content FROM old_versions ORDER BY id;
		DROP TABLE old_nodes;
		DROP TABLE old_versions;`)
	return err
}
