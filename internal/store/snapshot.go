package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// raw opens a database as it is, whatever its schema.
func raw(file string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+file+"?mode=rw&_pragma=busy_timeout(5000)&_txlock=immediate")
	if err == nil {
		db.SetMaxOpenConns(1)
	}
	return db, err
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

// Parts are what a backup may hold.
type Parts struct {
	Notes bool `json:"notes"` // notes, projects and their history
	Files bool `json:"files"` // stored files and their history
	Vault bool `json:"vault"`
}

// ParseParts reads "notes,files,vault"; nothing means everything.
func ParseParts(text string) (p Parts, err error) {
	if text == "" {
		return Parts{true, true, true}, nil
	}
	for _, name := range strings.Split(text, ",") {
		switch name {
		case "notes":
			p.Notes = true
		case "files":
			p.Files = true
		case "vault":
			p.Vault = true
		default:
			return p, errors.New("the parts of a backup are notes, files and vault")
		}
	}
	return p, nil
}

// Snapshot is a copy of some parts at one moment.
type Snapshot struct {
	Secrets []Secret // as stored; they are not in the copy
	Blobs   []Blob   // their bytes are not in the copy either
	Notes   int
	Files   int
}

const (
	dropNotes = `DELETE FROM files;
		DELETE FROM nodes WHERE NOT dir AND hash='';
		DELETE FROM versions WHERE id NOT IN (SELECT version FROM version_files);`
	dropFiles = `DELETE FROM nodes WHERE hash<>'';
		DELETE FROM versions WHERE id IN (SELECT version FROM version_files);
		DELETE FROM version_files;`
	// Who can get in is about now, not about the moment of a backup.
	dropRest = `DELETE FROM user; DELETE FROM tokens; DELETE FROM grants; DELETE FROM devices; DELETE FROM audit;
		DELETE FROM backup_key; DELETE FROM vault; DELETE FROM meta WHERE key<>'rev';`
	dropEmptyFolders = `DELETE FROM nodes WHERE dir AND NOT EXISTS(
		SELECT 1 FROM nodes c WHERE NOT c.dir AND c.path>nodes.path||'/' AND c.path<nodes.path||'0');`
)

// Snapshot copies the chosen parts of the live database to file, which must be
// empty or not exist.
func (s *Store) Snapshot(ctx context.Context, file string, parts Parts) (out Snapshot, err error) {
	if _, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, file); err != nil {
		return out, err
	}
	db, err := raw(file)
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	copied := &Store{db: db, Now: s.Now}
	err = copied.Tx(ctx, func(tx *sql.Tx) error {
		if parts.Vault {
			if out.Secrets, err = copied.Secrets(ctx, tx); err != nil {
				return err
			}
		}
		drop := dropRest
		if !parts.Notes {
			drop += dropNotes
		}
		if !parts.Files {
			drop += dropFiles + `DELETE FROM blobs;`
		}
		if !parts.Notes {
			drop += dropEmptyFolders
		}
		if _, err := tx.ExecContext(ctx, drop); err != nil {
			return err
		}
		if out.Blobs, err = copied.Blobs(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE hash=''),count(*) FILTER (WHERE hash<>'')
			FROM nodes WHERE NOT dir`).Scan(&out.Notes, &out.Files)
	})
	if err == nil {
		_, err = db.ExecContext(ctx, `VACUUM`) // what was dropped leaves the file
	}
	return out, err
}
