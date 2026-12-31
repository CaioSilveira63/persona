package backup

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CaioSilveira63/persona/internal/bucket"
	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vault"
)

const (
	password = "correct horse battery"
	secret   = "s3cret-value-of-the-vault"
	photo    = "\x89PNG\r\n\x1a\nphoto"
)

var everything = store.Parts{Notes: true, Files: true, Vault: true}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// machine is a server of its own, with its own vault key.
func machine(t *testing.T, key byte) (*commands.App, string) {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "p.db"))
	must(t, err)
	t.Cleanup(func() { db.Close() })
	v, err := vault.New(db, base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{key}, 32)))
	must(t, err)
	pair, err := NewKey(password)
	must(t, err)
	must(t, db.SetUser(t.Context(), "u", "hash", pair))
	return &commands.App{Store: db, Vault: v, Bucket: bucket.NewFolder(filepath.Join(dir, "files"))}, dir
}

func run(t *testing.T, a *commands.App, line string) string {
	t.Helper()
	res, err := a.Exec(t.Context(), line, "t", true)
	if err != nil {
		t.Fatal(line, err)
	}
	return res.Output
}

func fill(t *testing.T, a *commands.App) {
	t.Helper()
	_, err := a.Write(t.Context(), "/house/note.md", "first\n", 0, "t")
	must(t, err)
	_, err = a.Edit(t.Context(), "/house/note.md", "first", "second", false, 0, "t")
	must(t, err)
	_, err = a.PutFile(t.Context(), "/photos/a.png", strings.NewReader(photo), 0, "t")
	must(t, err)
	run(t, a, "mkdir /empty")
	run(t, a, "vault set token -d 'a token' "+secret)
}

func save(t *testing.T, a *commands.App, dir string, parts store.Parts) string {
	t.Helper()
	b, err := Prepare(t.Context(), a, filepath.Join(dir, "work"), parts)
	must(t, err)
	var out bytes.Buffer
	must(t, b.Write(t.Context(), &out))
	must(t, b.Close())
	for _, plain := range []string{secret, "second", "photo", "casa"} {
		if bytes.Contains(out.Bytes(), []byte(plain)) {
			t.Fatal("readable in the backup:", plain)
		}
	}
	if left, _ := os.ReadDir(filepath.Join(dir, "work")); len(left) != 0 {
		t.Fatal("work files left", left)
	}
	file := filepath.Join(t.TempDir(), "b")
	must(t, os.WriteFile(file, out.Bytes(), 0o600))
	return file
}

func check(t *testing.T, a *commands.App) {
	t.Helper()
	if got := run(t, a, "cat /house/note.md"); got != "second\n" {
		t.Fatal(got)
	}
	if got := run(t, a, "history /house/note.md"); !strings.Contains(got, "edit") {
		t.Fatal(got)
	}
	if got := run(t, a, "vault get token"); !strings.Contains(got, secret) {
		t.Fatal(got)
	}
	_, blob, body, err := a.OpenFile(t.Context(), "/photos/a.png", 0)
	must(t, err)
	defer body.Close()
	if blob.Size != int64(len(photo)) {
		t.Fatal(blob)
	}
	run(t, a, "ls /empty")
}

// A full backup brings everything to another machine, with another vault key.
func TestFullBackup(t *testing.T) {
	a, dir := machine(t, 1)
	fill(t, a)
	file := save(t, a, dir, everything)
	b, other := machine(t, 2)
	run(t, b, "mkdir /gone")
	_, err := b.Write(t.Context(), "/house/note.md", "of the other machine", 0, "t")
	must(t, err)
	before := revision(t, b)

	if err := Restore(t.Context(), b, other, file, "not the password", everything, "t"); err != ErrPassword {
		t.Fatal(err)
	}
	m, err := Inspect(file, password)
	must(t, err)
	if m.Files != 1 || m.Entries != 1 || m.Parts != everything {
		t.Fatal(m)
	}
	must(t, Restore(t.Context(), b, other, file, password, everything, "t"))
	check(t, b)
	if strings.Contains(run(t, b, "ls /"), "gone") {
		t.Fatal("what was there is still there")
	}
	if revision(t, b) <= before {
		t.Fatal("revisions went back")
	}
	if name, _, ok, _ := b.Store.User(t.Context()); !ok || name != "u" {
		t.Fatal("the account is lost")
	}
	// Restoring again, over itself, works too.
	must(t, Restore(t.Context(), b, other, file, password, everything, "t"))
	check(t, b)
}

func revision(t *testing.T, a *commands.App) (rev int64) {
	t.Helper()
	must(t, a.Store.Tx(t.Context(), func(tx *sql.Tx) (err error) {
		rev, err = a.Store.Revision(t.Context(), tx)
		return err
	}))
	return rev
}

// Parts that are not restored stay as they are.
func TestParts(t *testing.T) {
	a, dir := machine(t, 1)
	fill(t, a)
	full := save(t, a, dir, everything)
	for _, x := range []struct {
		parts     store.Parts
		has, lost string // paths after restoring over a changed machine
	}{
		{store.Parts{Notes: true}, "/house/note.md /mine/b.png", "/mine/m.md /photos/a.png"},
		{store.Parts{Files: true}, "/mine/m.md /photos/a.png", "/house/note.md /mine/b.png"},
		{store.Parts{Vault: true}, "/mine/m.md /mine/b.png", "/house/note.md /photos/a.png"},
	} {
		// From a full backup, and from one that only has the part.
		for _, file := range []string{full, save(t, a, dir, x.parts)} {
			b, other := machine(t, 2)
			_, err := b.Write(t.Context(), "/mine/m.md", "mine", 0, "t")
			must(t, err)
			_, err = b.PutFile(t.Context(), "/mine/b.png", strings.NewReader(photo+"b"), 0, "t")
			must(t, err)
			must(t, Restore(t.Context(), b, other, file, password, x.parts, "t"))
			all := run(t, b, "find / -type f")
			for _, path := range strings.Fields(x.has) {
				if !strings.Contains(all, path+"\n") {
					t.Fatal(x.parts, path, "missing in", all)
				}
			}
			for _, path := range strings.Fields(x.lost) {
				if strings.Contains(all, path+"\n") {
					t.Fatal(x.parts, path, "still in", all)
				}
			}
			if strings.Contains(run(t, b, "vault list"), "token") != x.parts.Vault {
				t.Fatal("wrong vault", x.parts)
			}
		}
	}
	only := save(t, a, dir, store.Parts{Notes: true})
	if err := Restore(t.Context(), a, dir, only, password, everything, "t"); err == nil {
		t.Fatal("restored parts that are not there")
	}
}

// A broken backup changes nothing.
func TestDamaged(t *testing.T) {
	a, dir := machine(t, 1)
	fill(t, a)
	data, err := os.ReadFile(save(t, a, dir, everything))
	must(t, err)
	b, other := machine(t, 2)
	before := run(t, b, "tree")
	for _, bad := range [][]byte{nil, []byte("holiday photo, long enough"), data[:40], data[:len(data)/2], data[:len(data)-30],
		append(bytes.Clone(data[:len(data)-60]), bytes.Repeat([]byte{7}, 60)...)} {
		file := filepath.Join(t.TempDir(), "b")
		must(t, os.WriteFile(file, bad, 0o600))
		if err := Restore(t.Context(), b, other, file, password, everything, "t"); err != errDamaged && err != errNotBackup {
			t.Fatal(len(bad), "of", len(data), "gave", err)
		}
		if run(t, b, "tree") != before {
			t.Fatal("changed by a broken backup")
		}
	}
}
