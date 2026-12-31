package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CaioSilveira63/persona/internal/store"
)

const png = "\x89PNG\r\n\x1a\n-- pixels"

func store1(t *testing.T, a *App, path, content string, version int64) int64 {
	t.Helper()
	rev, err := a.PutFile(t.Context(), path, strings.NewReader(content), version, "t")
	if err != nil {
		t.Fatal(path, err)
	}
	return rev
}

// A stored file behaves like any other in the tree, and its bytes last as long
// as something can still bring it back.
func TestStoredFiles(t *testing.T) {
	a, file := newApp(t)
	ctx := t.Context()
	put(t, a, "/house/index.md", "![plan](/house/plan.png)\n")
	rev := store1(t, a, "/house/plan.png", png, 0)
	for _, bad := range []struct {
		path    string
		version int64
	}{{"/house/plan.png", 0}, {"/house/plan.png", rev + 9}, {"/x.md", 0}, {"/x/project.json", 0}, {"/house", 0}} {
		if _, err := a.PutFile(ctx, bad.path, strings.NewReader("x"), bad.version, "t"); err == nil {
			t.Fatal("accepted", bad)
		}
	}
	has(t, run(t, a, "tree /house"), "plan.png")
	res, err := a.Exec(ctx, "cat /house/plan.png", "t", false)
	if err != nil || res.Image == nil || res.Image.Type != "image/png" {
		t.Fatal(res, err)
	}
	has(t, res.Output, "image/png", "https://p.example/f/house/plan.png")
	fail(t, a, "mv /house/plan.png /house/plan.md", "only notes")
	fail(t, a, "mv /house/index.md /house/index.png", "*.md")
	run(t, a, "mv /house/plan.png /house/new.png")
	has(t, run(t, a, "cat /house/index.md"), "(/house/new.png)")
	run(t, a, "rm /house/new.png")

	files := filepath.Join(filepath.Dir(file), "files")
	count := func() (n int) {
		filepath.WalkDir(files, func(_ string, d os.DirEntry, _ error) error {
			if !d.IsDir() {
				n++
				os.Chtimes(filepath.Join(files, d.Name()[:2], d.Name()), time.Time{}, time.Now().Add(-2*unusedFor))
			}
			return nil
		})
		return n
	}
	count() // makes them old
	if err := a.cleanUp(ctx); err != nil || count() != 1 {
		t.Fatal("bytes of a deleted file are gone", err)
	}
	id := strings.Fields(run(t, a, "history /house/new.png"))[0]
	has(t, run(t, a, "history show "+id[1:]), "image/png")
	run(t, a, "restore "+id[1:])
	if _, b, body, err := a.OpenFile(ctx, "/house/new.png", 0); err != nil || b.Size != int64(len(png)) {
		t.Fatal(b, err)
	} else {
		body.Close()
	}
	run(t, a, "rm /house/new.png")
	a.Store.Now = func() time.Time { return time.Now().Add(store.HistoryRetention + time.Hour) }
	if err := a.cleanUp(ctx); err != nil || count() != 0 {
		t.Fatal("bytes outlived the history", err)
	}
}

func TestStorageLimits(t *testing.T) {
	a, _ := newApp(t)
	ctx := t.Context()
	if err := a.Store.SetLimits(ctx, store.Limits{File: 1 << 20, Total: 1 << 20}); err != nil {
		t.Fatal(err)
	}
	try := func(path, content string) error {
		_, err := a.PutFile(ctx, path, strings.NewReader(content), 0, "t")
		return err
	}
	if err := try("/a", strings.Repeat("a", 1<<20+1)); err == nil {
		t.Fatal("over the file limit")
	}
	if err := try("/a", strings.Repeat("a", 1<<20)); err != nil {
		t.Fatal(err)
	}
	if err := try("/b", "b"); err == nil {
		t.Fatal("over the total")
	}
	// The same bytes take no more space.
	if err := try("/c", strings.Repeat("a", 1<<20)); err != nil {
		t.Fatal(err)
	}
}
