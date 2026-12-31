package commands

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CaioSilveira63/persona/internal/bucket"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vault"
)

const secretValue = "s3cr3t-value-123456"

func newApp(t *testing.T) (*App, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "p.db")
	db, err := store.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	v, err := vault.New(db, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	return &App{Store: db, Vault: v, Bucket: bucket.NewFolder(filepath.Join(filepath.Dir(file), "files")), BaseURL: "https://p.example"}, file
}

// put writes a markdown file as the agents do, bypassing the terminal.
func put(t *testing.T, a *App, path, content string) {
	t.Helper()
	if _, err := a.Write(context.Background(), path, content, 0, "test"); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func run(t *testing.T, a *App, line string) string {
	t.Helper()
	res, err := a.Exec(context.Background(), line, "test", true)
	if err != nil {
		t.Fatalf("%s: %v", line, err)
	}
	return res.Output + res.Notes
}

func fail(t *testing.T, a *App, line, want string) {
	t.Helper()
	_, err := a.Exec(context.Background(), line, "test", true)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("%s: want error %q, got %v", line, want, err)
	}
}

func has(t *testing.T, out string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(out, p) {
			t.Fatalf("missing %q in:\n%s", p, out)
		}
	}
}

func TestSeed(t *testing.T) {
	a, _ := newApp(t)
	has(t, run(t, a, "ls"), "personal/", "index.md", "update the existing entry", "Consult /personal/")
}

func TestFiles(t *testing.T) {
	a, _ := newApp(t)
	ctx := context.Background()
	has(t, run(t, a, "mkdir -p /app/docs && mkdir /app/x"), "created /app/docs/", "created /app/x/")
	if _, err := a.Write(ctx, "/app/docs/a.md", "# A\nRed wine\nwhite\n", 0, "t"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Write(ctx, "/app/index.md", "# app\n\nThe app rules\n", 0, "t"); err != nil {
		t.Fatal(err)
	}
	has(t, run(t, a, "ls /app"), "docs/", "The app rules", "folder rules")
	has(t, run(t, a, "ls -l /app/docs"), "a.md", "B v")
	has(t, run(t, a, "tree /app"), "docs/", "a.md")
	if strings.Contains(run(t, a, "tree -L 1 /app"), "a.md") {
		t.Fatal("depth ignored")
	}
	has(t, run(t, a, "cat /app/docs/a.md"), "Red wine", "[/app/docs/a.md v")
	has(t, run(t, a, "cat -n /app/docs/a.md"), "2\tRed wine")
	has(t, run(t, a, "grep -ri WINE /app"), "/app/docs/a.md:Red wine")
	has(t, run(t, a, "grep -n wine /app/docs/a.md"), "2:Red wine")
	has(t, run(t, a, "grep -l -F 'Red w'"), "/app/docs/a.md")
	has(t, run(t, a, "grep -c i /app/docs/a.md"), "2")
	has(t, run(t, a, "grep -v -e white /app/docs/a.md"), "# A")
	has(t, run(t, a, "grep 'R.d' /app"), "Red wine")
	has(t, run(t, a, "find /app -name '*.md' -type f"), "/app/docs/a.md", "/app/index.md")
	has(t, run(t, a, "find / -iname 'DOCS' -type d -maxdepth 2"), "/app/docs/")
	if out := run(t, a, "cat /app/docs/a.md | grep -v '#' | head -n 1"); !strings.HasPrefix(out, "Red wine\n") || strings.Contains(out, "white") {
		t.Fatal(out)
	}
	if out := run(t, a, "tail -n 1 /app/docs/a.md"); !strings.HasPrefix(out, "white\n") {
		t.Fatal(out)
	}
	if out := run(t, a, "head -1 /app/docs/a.md"); !strings.HasPrefix(out, "# A\n") {
		t.Fatal(out)
	}
	has(t, run(t, a, "help"), "tree", "vault", "restore")
	has(t, run(t, a, "mv /app/docs /app/notes"), "moved")
	has(t, run(t, a, "grep -r wine /"), "/app/notes/a.md")
	fail(t, a, "mv /app /app/notes", "into itself")
	fail(t, a, "rm /app", "rm -r")
	fail(t, a, "rm -r /", "root")
	has(t, run(t, a, "rm -r /app"), "removed")
	if strings.Contains(run(t, a, "grep -r wine /"), "a.md") {
		t.Fatal("index kept removed file")
	}
	run(t, a, "rm -f /nothing")
}

func TestVersionsAndHistory(t *testing.T) {
	a, _ := newApp(t)
	ctx := context.Background()
	if _, err := a.Write(ctx, "personal/w.md", "one", 0, "t"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Write(ctx, "personal/w.md", "two", 0, "t"); err == nil || !strings.Contains(err.Error(), "read it first") {
		t.Fatal("blind overwrite allowed", err)
	}
	n := rev(t, a, "personal/w.md")
	if _, err := a.Write(ctx, "personal/w.md", "two", n, "t"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Write(ctx, "personal/w.md", "three", n, "t"); err == nil || !strings.Contains(err.Error(), "read it again") {
		t.Fatal("stale overwrite allowed", err)
	}
	if _, err := a.Edit(ctx, "personal/w.md", "two", "x", false, n, "t"); err == nil {
		t.Fatal("stale edit allowed")
	}
	if _, err := a.Edit(ctx, "personal/w.md", "nope", "x", false, 0, "t"); err == nil {
		t.Fatal("missing text accepted")
	}
	if _, err := a.Edit(ctx, "personal/w.md", "two", "2 2", false, 0, "t"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Edit(ctx, "personal/w.md", "2", "3", false, 0, "t"); err == nil {
		t.Fatal("ambiguous edit accepted")
	}
	if _, err := a.Edit(ctx, "personal/w.md", "2", "3", true, 0, "t"); err != nil {
		t.Fatal(err)
	}
	run(t, a, "rm /personal/w.md")
	out := run(t, a, "history /personal/w.md")
	has(t, out, "rm", "edit", "write", "test")
	last := strings.TrimPrefix(strings.Fields(out)[0], "#")
	has(t, run(t, a, "history show "+last), "3 3")
	has(t, run(t, a, "restore "+last), "restored /personal/w.md")
	has(t, run(t, a, "cat /personal/w.md"), "3 3")
	has(t, run(t, a, "history"), "/personal/w.md")

	a.Store.Now = func() time.Time { return time.Now().Add(91 * 24 * time.Hour) }
	has(t, run(t, a, "history"), "no previous versions")
	fail(t, a, "restore "+last, "not found")
}

func rev(t *testing.T, a *App, path string) int64 {
	t.Helper()
	tx := func() (n int64) {
		res, err := a.Exec(context.Background(), "cat "+path, "t", false)
		if err != nil {
			t.Fatal(err)
		}
		f := res.Notes[strings.LastIndex(res.Notes, " v")+2:]
		for _, c := range strings.TrimSuffix(f, "]") {
			n = n*10 + int64(c-'0')
		}
		return n
	}
	return tx()
}

func TestVault(t *testing.T) {
	a, dbFile := newApp(t)
	ctx := context.Background()
	fail(t, a, "vault set token "+secretValue, "description")
	has(t, run(t, a, "vault set token -d 'API token' "+secretValue), "vault:token")
	has(t, run(t, a, "vault set key -d 'A key' <<'EOF'\nline$1\nline2\nEOF"), "stored")
	has(t, run(t, a, "vault list"), "token  API token", "key  A key")
	// A new value keeps the description.
	run(t, a, "vault set token "+secretValue)
	has(t, run(t, a, "vault list"), "token  API token")
	fail(t, a, "vault set other -d "+secretValue+" "+secretValue, "description contains")
	has(t, run(t, a, "vault get vault:token"), secretValue)
	has(t, run(t, a, "vault get key"), "line$1\nline2")
	has(t, run(t, a, "vault link token"), "https://p.example/reveal/token")
	run(t, a, "mkdir /app")

	// The value never reaches files, names, history or search.
	for _, err := range []error{
		second(a.Write(ctx, "app/x.md", "token is "+secretValue, 0, "t")),
		second(a.Write(ctx, "app/"+secretValue+".md", "x", 0, "t")),
		second(a.Exec(ctx, "mkdir /app/"+secretValue, "t", true)),
		second(a.Exec(ctx, "vault set p -d "+secretValue+" short", "t", true)),
	} {
		if err == nil || !strings.Contains(err.Error(), "vault") {
			t.Fatal("value stored in the tree", err)
		}
	}
	a.Write(ctx, "app/y.md", "ok", 0, "t")
	if _, err := a.Edit(ctx, "app/y.md", "ok", secretValue, false, 0, "t"); err == nil {
		t.Fatal("value stored by edit")
	}
	if _, err := a.Exec(ctx, "mv /app/y.md /app/"+secretValue+".md", "t", true); err == nil {
		t.Fatal("value stored by mv")
	}
	a.Write(ctx, "app/z.md", "already-leaked-value", 0, "t")
	has(t, run(t, a, "vault set late -d x already-leaked-value"), "WARNING", "/app/z.md")

	data, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	wal, _ := os.ReadFile(dbFile + "-wal")
	if bytes.Contains(append(data, wal...), []byte(secretValue)) {
		t.Fatal("plaintext in the database")
	}
	_, err = a.Exec(ctx, "vault set token a b c", "t", true)
	if err == nil || strings.Contains(err.Error(), " b ") {
		t.Fatal("bad error", err)
	}
	has(t, run(t, a, "vault rm token"), "removed")
	fail(t, a, "vault get token", "not found")
	fail(t, a, "vault set a/b y", "no slashes")

	export, err := a.Export(ctx, "t")
	if err != nil {
		t.Fatal(err)
	}
	var zipped bytes.Buffer
	if err := export(&zipped); err != nil {
		t.Fatal(err)
	}
	r, err := zip.NewReader(bytes.NewReader(zipped.Bytes()), int64(zipped.Len()))
	if err != nil {
		t.Fatal(err)
	}
	names := ""
	for _, f := range r.File {
		names += f.Name + " "
	}
	has(t, names, "index.md", "app/z.md", "personal/")
	if strings.Contains(names, "vault") {
		t.Fatal(names)
	}
}

func second[T any](_ T, err error) error { return err }

func TestReadNeverChanges(t *testing.T) {
	a, _ := newApp(t)
	put(t, a, "/personal/t.md", "one\n")
	run(t, a, "vault set n -d x abcdefghij")
	before := run(t, a, "tree && history && vault list && cat /personal/t.md")
	for _, line := range []string{
		"mkdir /x", "mv /personal /y", "rm /personal/t.md", "rm -r /personal", "restore 1",
		"vault set n other", "vault rm n",
		"ls && rm -r /personal", "ls; mkdir /x", "cat /index.md | rm -r /personal",
	} {
		_, err := a.Exec(context.Background(), line, "t", false)
		if err == nil || !strings.Contains(err.Error(), "read") && !strings.Contains(err.Error(), "pipe") {
			t.Fatalf("read ran %q: %v", line, err)
		}
	}
	if after := run(t, a, "tree && history && vault list && cat /personal/t.md"); after != before {
		t.Fatal("state changed")
	}
}

func TestRefusedSyntax(t *testing.T) {
	a, _ := newApp(t)
	for _, line := range []string{
		"ls > /tmp/x", "cat < /etc/passwd", "ls $(id)", "ls `id`", "ls $HOME", "echo hi", "sh -c ls",
		"ls &", "! ls", "X=1 ls", "ls *.md", "ls || rm x", "(ls)", "for i in a; do ls; done", "ls --color", "ls -Z", "f() { ls; }",
		"ls \"$(id)\"", "mkdir x/{a,b}", "cat f{1..3}.md", "cat <<EOF\n$(id)\nEOF", "", strings.Repeat("ls;", 30), strings.Repeat("a", 70000),
	} {
		if _, err := a.Exec(context.Background(), line, "t", true); err == nil {
			t.Fatalf("accepted %.60q", line)
		}
	}
	fail(t, a, "curl http://x", "supported:")
	for _, p := range []string{"../../etc/passwd", "/a/../../x"} {
		if _, err := a.Exec(context.Background(), "cat "+p, "t", false); err == nil || !strings.Contains(err.Error(), "not found") {
			t.Fatal(p, err)
		}
	}
}

func TestBounds(t *testing.T) {
	a, _ := newApp(t)
	ctx := context.Background()
	if _, err := a.Write(ctx, "big.md", strings.Repeat("line of text\n", 10000), 0, "t"); err != nil {
		t.Fatal(err)
	}
	out := run(t, a, "cat /big.md")
	if len(out) > MaxOutput+500 {
		t.Fatal("unbounded", len(out))
	}
	has(t, out, "truncated")
	has(t, run(t, a, "grep line /big.md"), "stopped at")
	if _, err := a.Write(ctx, "huge.md", strings.Repeat("x", store.MaxFile+1), 0, "t"); err == nil {
		t.Fatal("oversized file")
	}
	if _, err := a.Write(ctx, "x.txt", "x", 0, "t"); err == nil {
		t.Fatal("non markdown file")
	}
}

func TestHistoryNeverKeepsValues(t *testing.T) {
	a, _ := newApp(t)
	ctx := context.Background()
	a.Write(ctx, "a.md", "key: leaked-token-value end", 0, "t")
	a.Write(ctx, "b.md", "other leaked-token-value", 0, "t")
	if _, err := a.Edit(ctx, "a.md", "end", "END", false, 0, "t"); err != nil {
		t.Fatal(err)
	}
	// A value with surrounding space is still found.
	has(t, run(t, a, "vault set t -d x ' leaked-token-value '"), "WARNING", "/a.md")
	if _, err := a.Edit(ctx, "a.md", "leaked-token-value", "vault:t", false, 0, "t"); err != nil {
		t.Fatal(err)
	}
	run(t, a, "rm /b.md")
	for _, line := range strings.Split(strings.TrimSpace(run(t, a, "history")), "\n") {
		id := strings.TrimPrefix(strings.Fields(line)[0], "#")
		if strings.Contains(run(t, a, "history show "+id), "leaked-token-value") {
			t.Fatal("value kept in history", line)
		}
	}
}

func TestExpensivePattern(t *testing.T) {
	a, _ := newApp(t)
	fail(t, a, "grep '"+strings.Repeat(".{1000}", 70)+"b' /", "too complex")
	fail(t, a, "grep '(' /", "bad pattern")
}

func TestOverlappingValues(t *testing.T) {
	a, _ := newApp(t)
	const url = "db://u:HUNTER2HUNTER2@h/x?key=TAILSECRET999"
	a.Write(context.Background(), "a.md", url, 0, "t")
	run(t, a, "vault set a_pass -d x HUNTER2HUNTER2 && vault set b_url -d x '"+url+"' && rm /a.md")
	id := strings.TrimPrefix(strings.Fields(run(t, a, "history /a.md"))[0], "#")
	if out := run(t, a, "history show "+id); strings.Contains(out, "TAILSECRET") || strings.Contains(out, "HUNTER2") {
		t.Fatal(out)
	}
}

func TestEdgeCases(t *testing.T) {
	a, _ := newApp(t)
	ctx := context.Background()
	a.Write(ctx, "n.md", "0", 0, "t")
	for i := 1; i <= historyLimit+1; i++ {
		if _, err := a.Edit(ctx, "n.md", strconv.Itoa(i-1), strconv.Itoa(i), false, 0, "t"); err != nil {
			t.Fatal(err)
		}
	}
	has(t, run(t, a, "history /n.md"), "older versions exist")
	if strings.Contains(run(t, a, "history -n 100 /n.md"), "older versions") {
		t.Fatal("-n ignored")
	}
	fail(t, a, "history show", "usage")
	fail(t, a, "tail -n +2 /n.md", "non-negative")
	has(t, run(t, a, "find /n.md -name '*.md'"), "/n.md")
	run(t, a, "mkdir -p '/x/{a,b}'")
}

func TestFullVaultStillUpdates(t *testing.T) {
	a, _ := newApp(t)
	for i := range 500 {
		run(t, a, "vault set n"+strconv.Itoa(i)+" -d x short")
	}
	fail(t, a, "vault set extra -d x short", "full")
	run(t, a, "vault set n0 other")
}

func TestMultiLineValueKeepsFinalBreak(t *testing.T) {
	a, _ := newApp(t)
	for input, want := range map[string]string{"one\n": "one", "a\nb\n": "a\nb\n", "a\nb": "a\nb\n"} {
		if _, err := a.ExecArgs(context.Background(), []string{"vault", "set", "k", "-d", "x"}, &input, "t"); err != nil {
			t.Fatal(err)
		}
		got, err := a.Vault.Get(context.Background(), "k", "t")
		if err != nil || got != want {
			t.Fatalf("%q: %q %v", input, got, err)
		}
	}
}

// Skipping files by their text must not change what grep finds.
func TestGrepSkipsOnlyWhatCannotMatch(t *testing.T) {
	a, _ := newApp(t)
	put(t, a, "/g/a.md", "one Vinho two\nMAÇÃ\n")
	put(t, a, "/g/b.md", "a wi\u017fh\n")
	for line, want := range map[string]string{
		"grep -rl vinho /g":        "",
		"grep -rli vinho /g":       "/g/a.md\n",
		"grep -rli maçã /g":        "/g/a.md\n",
		"grep -rli wish /g":        "/g/b.md\n",
		"grep -rlE 'Vin[a-z]o' /g": "/g/a.md\n",
		"grep -rlE '^one' /g":      "/g/a.md\n",
		"grep -rc Vinho /g":        "/g/a.md:1\n/g/b.md:0\n",
		"grep -rlv Vinho /g":       "/g/a.md\n/g/b.md\n",
	} {
		if got := run(t, a, line); got != want {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
}
