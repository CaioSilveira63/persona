package backup

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CaioSilveira63/persona/internal/store"
)

func open(t *testing.T, file string) *store.Store {
	t.Helper()
	db, err := store.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func put(t *testing.T, db *store.Store, content string) (rev int64) {
	t.Helper()
	must(t, db.Tx(t.Context(), func(tx *sql.Tx) error {
		r, err := db.Put(t.Context(), tx, "a.md", content, "t", "write")
		rev = int64(r)
		return err
	}))
	return rev
}

func read(t *testing.T, db *store.Store) (content string) {
	t.Helper()
	must(t, db.Tx(t.Context(), func(tx *sql.Tx) error {
		n, err := db.Get(t.Context(), tx, "a.md")
		content = n.Content
		return err
	}))
	return content
}

func fixture(t *testing.T) (*Backups, string) {
	file := filepath.Join(t.TempDir(), "p.db")
	return New(file, filepath.Join(filepath.Dir(file), "backups")), file
}

// A restore brings the notes back but not who could get in back then.
func TestRestore(t *testing.T) {
	b, file := fixture(t)
	ctx := t.Context()
	db := open(t, file)
	must(t, db.SetUser(ctx, "u", "old"))
	stolen := []byte("stolen")
	id, err := db.AddToken(ctx, "stolen", stolen, time.Hour)
	must(t, err)
	put(t, db, "good")
	made, err := b.Create(ctx, db, Manual)
	must(t, err)

	last := put(t, db, "bad")
	_, err = db.RevokeToken(ctx, id)
	must(t, err)
	must(t, db.SetUser(ctx, "u", "new"))
	must(t, b.Stage(ctx, made.Name))
	if read(t, db) != "bad" {
		t.Fatal("staging changed the running database")
	}
	must(t, db.Close())
	must(t, b.Apply(ctx))
	must(t, b.Apply(ctx)) // nothing left to do

	db = open(t, file)
	defer db.Close()
	if got := read(t, db); got != "good" {
		t.Fatal(got)
	}
	if _, hash, _, _ := db.User(ctx); hash != "new" {
		t.Fatal("old password is back")
	}
	if _, ok, _ := db.UseToken(ctx, stolen); ok {
		t.Fatal("revoked token is back")
	}
	if rev := put(t, db, "later"); rev <= last {
		t.Fatal("revision reused", rev, last)
	}
	all, err := b.List()
	if err != nil || len(all) != 2 {
		t.Fatal(all, err)
	}
	for _, x := range all {
		if x.Kind != BeforeRestore {
			continue
		}
		path, err := b.Path(x.Name)
		must(t, err)
		old := open(t, path)
		defer old.Close()
		if read(t, old) != "bad" {
			t.Fatal("what was replaced is lost")
		}
	}
}

// A new machine takes the backup whole; a damaged database is kept aside and
// everyone is signed out.
func TestRestoreWithoutDatabase(t *testing.T) {
	for _, damaged := range []bool{false, true} {
		b, file := fixture(t)
		ctx := t.Context()
		db := open(t, file)
		must(t, db.SetUser(ctx, "u", "hash"))
		_, err := db.AddToken(ctx, "agent", []byte("x"), time.Hour)
		must(t, err)
		put(t, db, "good")
		made, err := b.Create(ctx, db, Daily)
		must(t, err)
		must(t, db.Close())
		if damaged {
			must(t, os.WriteFile(file, []byte(strings.Repeat("garbage ", 2000)), 0o600))
		} else {
			must(t, os.Remove(file))
		}
		must(t, b.Stage(ctx, made.Name))
		must(t, b.Apply(ctx))
		db = open(t, file)
		if read(t, db) != "good" {
			t.Fatal("not restored")
		}
		if _, ok, _ := db.UseToken(ctx, []byte("x")); ok == damaged {
			t.Fatal("damaged:", damaged, "token works:", ok)
		}
		must(t, db.Close())
		if kept, _ := filepath.Glob(file + ".damaged-*"); (len(kept) > 0) != damaged {
			t.Fatal(kept)
		}
	}
}

func TestStageRefuses(t *testing.T) {
	b, file := fixture(t)
	must(t, os.MkdirAll(b.dir, 0o700))
	bad := "2026-01-01T00-00-00Z-manual.db"
	must(t, os.WriteFile(filepath.Join(b.dir, bad), []byte("not a database"), 0o600))
	for _, name := range []string{bad, "../p.db", "", "2026-01-02T00-00-00Z-manual.db"} {
		if b.Stage(t.Context(), name) == nil {
			t.Fatal("accepted", name)
		}
	}
	if left, _ := filepath.Glob(file + "*"); len(left) != 0 {
		t.Fatal(left)
	}
}

func TestBeforeUpgrade(t *testing.T) {
	b, file := fixture(t)
	db := open(t, file)
	put(t, db, "x")
	must(t, db.Close())
	called := false
	db, err := store.OpenWith(file, func(*store.Store) error { called = true; return nil })
	must(t, err)
	db.Close()
	if called {
		t.Fatal("backed up a current database")
	}

	legacy := file + ".old"
	raw, err := sql.Open("sqlite", "file:"+legacy)
	must(t, err)
	_, err = raw.Exec(`CREATE TABLE nodes(path TEXT PRIMARY KEY)`)
	must(t, err)
	raw.Close()
	if _, err := store.OpenWith(legacy, func(*store.Store) error { return context.Canceled }); err == nil {
		t.Fatal("upgraded without its backup")
	}
	_ = b
}

func TestExpired(t *testing.T) {
	var all []Backup
	now := time.Date(2026, 12, 28, 3, 0, 0, 0, time.UTC)
	for i := range 100 {
		all = append(all, Backup{Kind: Daily, At: now.AddDate(0, 0, -i)})
	}
	for range 8 {
		all = append(all, Backup{Kind: Manual, At: now})
	}
	drop := expired(all)
	kept := len(all) - len(drop)
	if kept != keepDays+keepWeeks+keepOthers {
		t.Fatal(kept)
	}
}
