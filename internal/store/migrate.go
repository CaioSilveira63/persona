package store

import (
	"context"
	"database/sql"
	"fmt"
)

// migrations bring a database from one schema to the next; user_version counts
// the ones already applied. A new database runs them all. To change the schema,
// append a function here and leave the earlier ones as they are.
var migrations = []func(context.Context, *sql.Tx) error{splitTree}

// prepare applies the missing migrations, all or none, and seeds a new database.
// beforeUpgrade runs first when there is data to lose, and can stop it.
func (s *Store) prepare(ctx context.Context, beforeUpgrade func(*Store) error) error {
	version, existing, err := inspect(ctx, s.db)
	if err != nil {
		return err
	}
	if version == len(migrations) {
		return nil
	}
	if existing && beforeUpgrade != nil {
		if err := beforeUpgrade(s); err != nil {
			return fmt.Errorf("back up before the upgrade: %w", err)
		}
	}
	err = s.Tx(ctx, func(tx *sql.Tx) error {
		for i, migrate := range migrations[version:] {
			if err := migrate(ctx, tx); err != nil {
				return fmt.Errorf("migration %d: %w", version+i+1, err)
			}
		}
		if !existing {
			if err := s.seed(ctx, tx); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version=%d`, len(migrations)))
		return err
	})
	if err == nil && existing {
		_, err = s.db.ExecContext(ctx, `VACUUM`)
	}
	return err
}

// inspect tells the schema of a database and whether it holds a tree. It refuses
// one written by a newer program.
func inspect(ctx context.Context, db *sql.DB) (version int, existing bool, err error) {
	err = db.QueryRowContext(ctx, `SELECT (SELECT user_version FROM pragma_user_version),
		EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='nodes')`).Scan(&version, &existing)
	if err == nil && version > len(migrations) {
		err = fmt.Errorf("the database has schema %d, newer than this program (%d)", version, len(migrations))
	}
	return version, existing, err
}

// splitTree is migration 1: it separates the tree from the contents.
func splitTree(ctx context.Context, tx *sql.Tx) error {
	found, err := setAside(ctx, tx)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, schema1); err != nil || !found {
		return err
	}
	return bringBack(ctx, tx)
}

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
