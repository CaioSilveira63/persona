package store

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func open(t *testing.T, file string) *Store {
	t.Helper()
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func within(t *testing.T, s *Store, fn func(ctx context.Context, tx *sql.Tx) error) {
	t.Helper()
	if err := s.Tx(t.Context(), func(tx *sql.Tx) error { return fn(t.Context(), tx) }); err != nil {
		t.Fatal(err)
	}
}

// A database written before schema 1 keeps its tree and versions.
func TestMigrate(t *testing.T) {
	file := filepath.Join(t.TempDir(), "p.db")
	db, err := sql.Open("sqlite", "file:"+file)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE meta(key TEXT PRIMARY KEY, value INTEGER NOT NULL);
		INSERT INTO meta VALUES('seeded',1),('rev',9);
		CREATE TABLE nodes(path TEXT PRIMARY KEY, dir INTEGER NOT NULL, content TEXT NOT NULL DEFAULT '',
			rev INTEGER NOT NULL, updated_at INTEGER NOT NULL);
		INSERT INTO nodes VALUES('vinho',1,'',3,100),('vinho/a.md',0,'Maçã needle',9,200);
		CREATE VIRTUAL TABLE fts USING fts5(path UNINDEXED, content, tokenize='trigram');
		INSERT INTO fts VALUES('vinho/a.md','Maçã needle');
		CREATE TABLE versions(id INTEGER PRIMARY KEY AUTOINCREMENT, path TEXT NOT NULL, content TEXT NOT NULL,
			at INTEGER NOT NULL, conn TEXT NOT NULL, op TEXT NOT NULL);
		CREATE INDEX versions_path ON versions(path, id);
		INSERT INTO versions VALUES(7,'vinho/a.md','before',unixepoch(),'Claude','edit');`)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	for range 2 { // the second time there is nothing to do
		s := open(t, file)
		within(t, s, func(ctx context.Context, tx *sql.Tx) error {
			n, err := s.Get(ctx, tx, "vinho/a.md")
			if err != nil || n.Content != "Maçã needle" || n.Size != len(n.Content) || n.Rev != 9 || n.Updated.Unix() != 200 {
				t.Fatal(n, err)
			}
			v, err := s.Version(ctx, tx, 7)
			if err != nil || v.Content != "before" || v.Conn != "Claude" || v.Op != "edit" {
				t.Fatal(v, err)
			}
			all, err := s.Walk(ctx, tx, "")
			if len(all) != 2 {
				t.Fatal("seeded over a migrated tree", all)
			}
			return err
		})
		s.Close()
	}
}

// Contents follow their node when it moves, and deleted text leaves the disk.
func TestContents(t *testing.T) {
	file := filepath.Join(t.TempDir(), "p.db")
	s := open(t, file)
	within(t, s, func(ctx context.Context, tx *sql.Tx) error {
		_, err := s.Put(ctx, tx, "b/c.md", "zebu", "t", "write")
		return err
	})
	var seen []string
	within(t, s, func(ctx context.Context, tx *sql.Tx) error {
		if _, err := s.Move(ctx, tx, "b", "d", "t"); err != nil {
			return err
		}
		return s.Files(ctx, tx, "d", func(n Node) error {
			seen = append(seen, n.Path+" "+n.Content)
			return nil
		})
	})
	if !slices.Equal(seen, []string{"d/c.md zebu"}) {
		t.Fatal(seen)
	}
	within(t, s, func(ctx context.Context, tx *sql.Tx) error {
		if err := s.Remove(ctx, tx, "d", "t", true); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM versions`)
		return err
	})
	if _, err := s.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("zebu")) {
		t.Fatal("deleted text is still on disk")
	}
}

// Reading must not write: a use is recorded at most once a minute.
func TestUseIsThrottled(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "p.db"))
	now := time.Now()
	s.Now = func() time.Time { return now }
	hash := []byte(strings.Repeat("h", 32))
	if _, err := s.AddToken(t.Context(), "t", hash, time.Hour); err != nil {
		t.Fatal(err)
	}
	used := func() int64 {
		t.Helper()
		if _, ok, err := s.UseToken(t.Context(), hash); !ok || err != nil {
			t.Fatal(ok, err)
		}
		list, err := s.Tokens(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return list[0].LastUsed.Unix()
	}
	first := used()
	now = now.Add(30 * time.Second)
	if used() != first {
		t.Fatal("written again too soon")
	}
	now = now.Add(31 * time.Second)
	if used() != now.Unix() {
		t.Fatal("not written after a minute")
	}
}
