package cli

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CaioSilveira63/persona/internal/auth"
	"github.com/CaioSilveira63/persona/internal/backup"
	"github.com/CaioSilveira63/persona/internal/bucket"
	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/server"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vault"
)

// The test binary doubles as the CLI, since "persona run" replaces its process.
func TestMain(m *testing.M) {
	if os.Getenv("PERSONA_TEST_CLI") == "1" {
		if err := Run(os.Args[1:]); err != nil {
			os.Stderr.WriteString("persona: " + err.Error() + "\n")
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestCheckURL(t *testing.T) {
	for url, ok := range map[string]bool{
		"https://p.example": true, "http://localhost:8080": true, "http://127.0.0.1:1": true,
		"http://p.example": false, "https://u:p@p.example": false, "https://p.example/x": false, "ftp://x": false,
	} {
		if (checkURL(url) == nil) != ok {
			t.Fatal(url)
		}
	}
}

func TestClient(t *testing.T) {
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	v, err := vault.New(db, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	hash, _ := auth.HashPassword("a long test password")
	key, err := backup.NewKey("a long test password")
	if err != nil {
		t.Fatal(err)
	}
	db.SetUser(t.Context(), "alice", hash, key)
	h := httptest.NewServer(server.New(&commands.App{Store: db, Vault: v, Bucket: bucket.NewFolder(filepath.Join(dir, "files"))},
		server.Config{BaseURL: "http://localhost", WorkDir: filepath.Join(dir, "work")}))
	defer h.Close()
	conf := filepath.Join(dir, "conf", "config.json")

	sh := func(stdin string, args ...string) (string, bool) {
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = append(os.Environ(), "INHERITED=old", "PERSONA_TEST_CLI=1", "PERSONA_CONFIG="+conf)
		cmd.Stdin = strings.NewReader(stdin)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err == nil
	}
	ok := func(want, stdin string, args ...string) {
		t.Helper()
		out, success := sh(stdin, args...)
		if !success || !strings.Contains(out, want) {
			t.Fatal(args, out)
		}
	}
	bad := func(want, stdin string, args ...string) {
		t.Helper()
		out, success := sh(stdin, args...)
		if success || !strings.Contains(out, want) {
			t.Fatal(args, out)
		}
	}

	bad("not logged in", "", "ls")
	bad("invalid", "wrong password here\n", "login", h.URL, "--username", "alice")
	ok("logged in", "a long test password\n", "login", h.URL, "--username", "alice")
	if info, err := os.Stat(conf); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("config mode", err)
	}
	ok("personal/", "", "ls", "/")
	ok("wrote /personal/a.md", "hello world\n", "write", "/personal/a.md")
	bad("already exists", "x", "write", "/personal/a.md")
	ok("edited", "", "edit", "/personal/a.md", "world", "there")
	ok("hello there", "", "cat", "/personal/a.md")
	ok("hello", "", "grep", "-r", "hello", "/")
	ok("stored vault:tok", "cli-secret-value\n", "vault", "set", "tok", "-d", "x")
	ok("cli-secret-value", "", "vault", "get", "tok")
	ok("GOT=cli-secret-value", "", "run", "--env", "GOT=vault:tok", "--", "env")
	// A variable already set is replaced, not shadowed.
	if out, success := sh("", "run", "--env", "INHERITED=vault:tok", "--", "env"); !success ||
		!strings.Contains(out, "INHERITED=cli-secret-value") || strings.Contains(out, "INHERITED=old") {
		t.Fatal(out)
	}
	bad("not found", "", "run", "--env", "GOT=vault:none", "--", "env")
	bad("usage", "", "run", "--env", "BAD", "--", "env")
	big := bytes.Repeat([]byte("0123456789abcdef"), 17<<16) // more than one piece
	os.WriteFile(filepath.Join(dir, "big.bin"), big, 0o600)
	ok("stored /docs/big.bin", "", "put", "big.bin", "/docs/")
	bad("already exists", "", "put", "big.bin", "/docs/big.bin")
	ok("saved copy.bin", "", "get", "/docs/big.bin", "copy.bin")
	if got, _ := os.ReadFile(filepath.Join(dir, "copy.bin")); !bytes.Equal(got, big) {
		t.Fatal("file changed on the way", len(got))
	}
	ok("saved b.personabackup", "", "backup", "b.personabackup")
	if m, err := backup.Inspect(filepath.Join(dir, "b.personabackup"), "a long test password"); err != nil || m.Files != 1 {
		t.Fatal(m, err)
	}
	ok("saved out.zip", "", "export", "out.zip")
	if _, err := zip.OpenReader(filepath.Join(dir, "out.zip")); err != nil {
		t.Fatal(err)
	}
	ok("this one", "", "token", "list")
	bad("usage", "", "token", "create", "x")
	ok(`"serverInfo"`, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`+"\n"+`{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n", "mcp")
	ok("logged out", "", "logout")
	bad("not logged in", "", "ls")
}
