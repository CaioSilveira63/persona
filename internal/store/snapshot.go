package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Snapshot writes a consistent copy of the live database to file, which must be
// empty or not exist.
func (s *Store) Snapshot(ctx context.Context, file string) error {
	return snapshot(ctx, s.db, file)
}

func snapshot(ctx context.Context, db *sql.DB, file string) error {
	_, err := db.ExecContext(ctx, `VACUUM INTO ?`, file)
	return err
}

// raw opens a database as it is, whatever its schema.
func raw(file string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+file+"?mode=rw&_pragma=busy_timeout(5000)")
	if err == nil {
		db.SetMaxOpenConns(1)
	}
	return db, err
}

// SnapshotFile is Snapshot for a database that is not open, of any schema. It
// also leaves everything in the main file, with no log beside it.
func SnapshotFile(ctx context.Context, from, to string) error {
	db, err := raw(from)
	if err != nil {
		return err
	}
	return errors.Join(snapshot(ctx, db, to), db.Close())
}

// Check reports whether file is an intact Persona database this program can use.
func Check(ctx context.Context, file string) error {
	db, err := raw(file)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, existing, err := inspect(ctx, db); err != nil {
		return err
	} else if !existing {
		return errors.New("not a Persona database")
	}
	// Persona has no code inside its database, so a file with some is not a backup.
	var code bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type IN ('trigger','view'))`).Scan(&code); err != nil {
		return err
	} else if code {
		return errors.New("not a Persona database")
	}
	var result string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check(1)`).Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("the database is damaged: %s", result)
	}
	return nil
}

// access is who can get in and what they did: it is about now, not about the
// moment a backup was made.
var access = []struct{ table, columns string }{
	{"user", "id,name,hash"},
	{"tokens", "id,name,hash,created_at,expires_at,last_used"},
	{"grants", "token_id,client,refresh,access_until"},
	{"devices", "id,label,hash,created_at,last_used"},
	{"audit", "id,at,conn,action,target"},
}

// KeepAccess takes the account, connections, devices and audit log from the
// database in file, so that restoring an old copy neither revives a revoked
// connection nor brings back an old password. A database without an account has
// nothing to keep. Revisions continue after both, as they must never repeat.
func (s *Store) KeepAccess(ctx context.Context, file string) error {
	if _, err := s.db.ExecContext(ctx, `ATTACH ? AS now`, file); err != nil {
		return err
	}
	err := s.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE meta SET value=1+max(value,
			coalesce((SELECT value FROM now.meta WHERE key='rev'),0)) WHERE key='rev'`); err != nil {
			return err
		}
		var account bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM now.user)`).Scan(&account); err != nil || !account {
			return err
		}
		for _, t := range access {
			if _, err := tx.ExecContext(ctx, fmt.Sprintf(`DELETE FROM main.%[1]s;
				INSERT INTO main.%[1]s(%[2]s) SELECT %[2]s FROM now.%[1]s`, t.table, t.columns)); err != nil {
				return err
			}
		}
		return nil
	})
	_, detached := s.db.ExecContext(ctx, `DETACH now`)
	return errors.Join(err, detached)
}

// DropConnections signs out every device and disconnects every agent.
func (s *Store) DropConnections(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM grants; DELETE FROM tokens; DELETE FROM devices`)
	return err
}
