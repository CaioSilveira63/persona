package server

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vault"
)

const setupCode = "a-code-only-the-owner-has"

// startEmpty is a server on its first run, without a user.
func startEmpty(t *testing.T, code string) *Server {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	v, err := vault.New(db, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	return New(&commands.App{Store: db, Vault: v}, Config{BaseURL: "http://localhost:8080", SetupCode: code})
}

func visit(s *Server, host, path string) (int, string) {
	r := httptest.NewRequest("GET", "http://"+host+path, nil)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w.Code, w.Header().Get("Location")
}

func setup(s *Server, ip, code, pass string) (int, []*http.Cookie) {
	r := httptest.NewRequest("POST", "http://localhost:8080/api/web/setup",
		strings.NewReader(`{"code":"`+code+`","username":"alice","password":"`+pass+`"}`))
	r.RemoteAddr = ip + ":1"
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(webHeader, "1")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w.Code, w.Result().Cookies()
}

func TestSetup(t *testing.T) {
	s := startEmpty(t, setupCode)
	if code, to := visit(s, "localhost:8080", "/"); code != 302 || to != "/setup" {
		t.Fatal("first visit", code, to)
	}
	if code, _ := visit(s, "localhost:8080", "/setup"); code != 200 {
		t.Fatal("setup screen", code)
	}
	if code, _ := setup(s, "192.0.2.1", "wrong", password); code != 403 {
		t.Fatal("wrong code", code)
	}
	if code, _ := setup(s, "192.0.2.1", setupCode, "short"); code != 422 {
		t.Fatal("short password", code)
	}
	if code, cookies := setup(s, "192.0.2.1", setupCode, password); code != 200 || len(cookies) != 1 {
		t.Fatal("setup must also sign in", code, cookies)
	}
	if _, ok, err := s.store.BackupKey(t.Context()); err != nil || !ok {
		t.Fatal("the new account cannot make backups", err)
	}
	// The code works once: nobody can take over a Persona that has a user.
	if code, _ := setup(s, "192.0.2.1", setupCode, "another password"); code != 409 {
		t.Fatal("second setup", code)
	}
	if _, err := s.checkLogin(t.Context(), "192.0.2.1", "alice", password); err != nil {
		t.Fatal("the first password must still work:", err)
	}
	if code, to := visit(s, "localhost:8080", "/setup"); code != 302 || to != "/" {
		t.Fatal("setup screen afterwards", code, to)
	}
	if code, _ := visit(s, "localhost:8080", "/"); code != 200 {
		t.Fatal(code)
	}
}

func TestSetupLimitsGuesses(t *testing.T) {
	s := startEmpty(t, setupCode)
	for range 5 {
		setup(s, "192.0.2.1", "wrong", password)
	}
	if code, _ := setup(s, "192.0.2.1", setupCode, password); code != 429 {
		t.Fatal(code)
	}
}

func TestSetupNeedsACode(t *testing.T) {
	if code, _ := setup(startEmpty(t, ""), "192.0.2.1", "", password); code != 403 {
		t.Fatal(code)
	}
}

func TestLoopbackAddressGoesToLocalhost(t *testing.T) {
	s := startEmpty(t, setupCode)
	for _, host := range []string{"127.0.0.1:8080", "[::1]:8080"} {
		if code, to := visit(s, host, "/setup"); code != 302 || to != "http://localhost:8080/setup" {
			t.Fatal(host, code, to)
		}
	}
	s.cfg.BaseURL = "https://persona.example.com"
	if _, to := visit(s, "127.0.0.1:8080", "/setup"); to != "" {
		t.Fatal("a public Persona must not redirect to itself", to)
	}
}
