package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CaioSilveira63/persona/internal/auth"
	"github.com/CaioSilveira63/persona/internal/backup"
	"github.com/CaioSilveira63/persona/internal/bucket"
	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vault"
)

const password = "correct horse battery"

func start(t *testing.T) (*Server, *httptest.Server) {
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
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	key, err := backup.NewKey(password)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetUser(t.Context(), "alice", hash, key); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	s := New(&commands.App{Store: db, Vault: v, Bucket: bucket.NewFolder(filepath.Join(dir, "files"))},
		Config{WorkDir: filepath.Join(dir, "work")})
	h := httptest.NewServer(s)
	t.Cleanup(h.Close)
	s.cfg.BaseURL, s.app.BaseURL = h.URL, h.URL
	return s, h
}

func send(t *testing.T, method, target, token, body string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func login(t *testing.T, base, pass string) (int, string) {
	t.Helper()
	status, body := send(t, "POST", base+"/api/login", "", `{"username":"alice","password":"`+pass+`","name":"test"}`)
	var r struct{ Token string }
	json.Unmarshal([]byte(body), &r)
	return status, r.Token
}

func tool(t *testing.T, base, token, name string, args any) (string, bool) {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}})
	status, body := send(t, "POST", base+"/mcp", token, string(b))
	var r struct {
		Result struct {
			Content []struct{ Text string }
			IsError bool
		}
	}
	if err := json.Unmarshal([]byte(body), &r); err != nil || status != 200 || len(r.Result.Content) == 0 {
		t.Fatal(status, body)
	}
	return r.Result.Content[0].Text, r.Result.IsError
}

func TestUnauthenticated(t *testing.T) {
	_, h := start(t)
	_, want := send(t, "GET", h.URL+"/nothing", "", "")
	for _, c := range [][2]string{{"POST", "/mcp"}, {"GET", "/mcp"}, {"POST", "/api/exec"}, {"POST", "/api/write"},
		{"POST", "/api/edit"}, {"POST", "/api/secret"}, {"GET", "/api/export"}, {"GET", "/api/tokens"},
		{"DELETE", "/api/tokens/1"}, {"POST", "/api/logout"}, {"GET", "/login"}, {"GET", "/api/login"}, {"GET", "/api/web/tree"}} {
		for _, token := range []string{"", "psn_wrong"} {
			status, body := send(t, c[0], h.URL+c[1], token, "")
			if status != 401 || body != want {
				t.Fatal(c, status, body)
			}
		}
	}
	if status, body := send(t, "GET", h.URL+"/health", "", ""); status != 200 || body != "ok\n" {
		t.Fatal("health", status, body)
	}
}

func TestMCPAndAPI(t *testing.T) {
	_, h := start(t)
	status, token := login(t, h.URL, password)
	if status != 200 || token == "" {
		t.Fatal(status)
	}
	rpc := func(body string) (int, string) { return send(t, "POST", h.URL+"/mcp", token, body) }
	if s, b := rpc(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`); s != 200 || !strings.Contains(b, `"2025-06-18"`) {
		t.Fatal(b)
	}
	if s, _ := rpc(`{"jsonrpc":"2.0","method":"notifications/initialized"}`); s != 202 {
		t.Fatal(s)
	}
	_, list := rpc(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	for _, name := range []string{`"read"`, `"run"`, `"write"`, `"edit"`} {
		if !strings.Contains(list, name) {
			t.Fatal(list)
		}
	}
	for body, want := range map[string]string{
		`{"jsonrpc":"2.0","id":3,"method":"ping"}`:                                 `"result"`,
		`{"jsonrpc":"2.0","id":3,"method":"nope"}`:                                 "-32601",
		`[{"jsonrpc":"2.0","id":3,"method":"ping"}]`:                               "-32700",
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"shell"}}`: "-32602",
	} {
		if _, b := rpc(body); !strings.Contains(b, want) {
			t.Fatal(body, b)
		}
	}
	if s, _ := send(t, "GET", h.URL+"/mcp", token, ""); s != 405 {
		t.Fatal(s)
	}
	req, _ := http.NewRequest("POST", h.URL+"/mcp", strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Origin", "https://evil.example")
	if res, _ := http.DefaultClient.Do(req); res.StatusCode != 403 {
		t.Fatal("origin accepted")
	}

	if out, bad := tool(t, h.URL, token, "write", map[string]any{"path": "/personal/a.md", "content": "hello"}); bad {
		t.Fatal(out)
	}
	if out, bad := tool(t, h.URL, token, "edit", map[string]any{"path": "/personal/a.md", "old": "hello", "new": "bye"}); bad {
		t.Fatal(out)
	}
	if out, bad := tool(t, h.URL, token, "read", map[string]any{"command": "cat /personal/a.md"}); bad || !strings.HasPrefix(out, "bye\n[/personal/a.md v") {
		t.Fatal(out)
	}
	if out, bad := tool(t, h.URL, token, "run", map[string]any{"command": "mkdir /z"}); bad {
		t.Fatal(out)
	}
	if out, bad := tool(t, h.URL, token, "read", map[string]any{"command": "rm -r /z"}); !bad || !strings.Contains(out, "run tool") {
		t.Fatal(out)
	}
	if out, bad := tool(t, h.URL, token, "run", map[string]any{"command": "mkdir /k && cat /none.md"}); !bad || !strings.Contains(out, "created /k") {
		t.Fatal(out)
	}
	if out, bad := tool(t, h.URL, token, "read", map[string]any{"cmd": "ls"}); !bad {
		t.Fatal(out)
	}

	if s, b := send(t, "POST", h.URL+"/api/exec", token, `{"args":["vault","set","b","-d","x"],"stdin":"topsecret99\n"}`); s != 200 {
		t.Fatal(b)
	}
	if s, b := send(t, "POST", h.URL+"/api/secret", token, `{"ref":"vault:b"}`); s != 200 || !strings.Contains(b, "topsecret99") {
		t.Fatal(b)
	}
	if s, b := send(t, "POST", h.URL+"/api/write", token, `{"path":"a.md","content":"x"}`); s != 200 {
		t.Fatal(b)
	}
	if s, b := send(t, "POST", h.URL+"/api/edit", token, `{"path":"a.md","old":"x","new":"y"}`); s != 200 {
		t.Fatal(b)
	}
	if s, b := send(t, "GET", h.URL+"/api/export", token, ""); s != 200 || !strings.HasPrefix(b, "PK") {
		t.Fatal(s)
	}
	if s, _ := send(t, "POST", h.URL+"/api/exec", token, `{"args":["ls"],"x":1}`); s != 400 {
		t.Fatal(s)
	}
	if s, _ := send(t, "POST", h.URL+"/api/exec", token, `{"args":["ls","`+strings.Repeat("a", maxBody)+`"]}`); s != 400 {
		t.Fatal("body limit", s)
	}

	_, other := login(t, h.URL, password)
	_, tokens := send(t, "GET", h.URL+"/api/tokens", token, "")
	if !strings.Contains(tokens, `"current":true`) || strings.Contains(tokens, "psn_") {
		t.Fatal(tokens)
	}
	if s, _ := send(t, "DELETE", h.URL+"/api/tokens/2", token, ""); s != 200 {
		t.Fatal("revoke", s)
	}
	if s, _ := send(t, "GET", h.URL+"/api/tokens", other, ""); s != 401 {
		t.Fatal("revoked token works")
	}
	if s, _ := send(t, "POST", h.URL+"/api/logout", token, ""); s != 200 {
		t.Fatal(s)
	}
	if s, _ := send(t, "GET", h.URL+"/api/tokens", token, ""); s != 401 {
		t.Fatal("logged out token works")
	}
}

func TestExpiryAndLockout(t *testing.T) {
	s, h := start(t)
	_, token := login(t, h.URL, password)
	s.store.Now = func() time.Time { return time.Now().Add(DefaultTTL + time.Hour) }
	if status, _ := send(t, "GET", h.URL+"/api/tokens", token, ""); status != 401 {
		t.Fatal("expired token works")
	}
	s.store.Now = time.Now
	for i := range maxAttempts {
		if status, _ := login(t, h.URL, "wrong password!!"); status != 401 {
			t.Fatal(i, status)
		}
	}
	if status, _ := login(t, h.URL, password); status != 429 {
		t.Fatal("not locked", status)
	}
	s.limiter.Now = func() time.Time { return time.Now().Add(16 * time.Minute) }
	if status, _ := login(t, h.URL, password); status != 200 {
		t.Fatal("still locked", status)
	}
}

const maxAttempts = 5

func TestGlobalLockout(t *testing.T) {
	l := auth.NewLimiter()
	allowed := 0
	for i := range 200 {
		if l.Attempt(netip.AddrFrom4([4]byte{10, 0, byte(i), 1}).String()) {
			allowed++
		}
	}
	if allowed != 40 {
		t.Fatal(allowed)
	}
}

func TestRequireProxy(t *testing.T) {
	s, _ := start(t)
	s.cfg.RequireProxy, s.cfg.Proxy = true, netip.MustParseAddr("172.30.0.2")
	for remote, want := range map[string]int{"192.168.0.5:1": 401, "172.30.0.2:1": 200, "127.0.0.1:1": 200} {
		r := httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"username":"alice","password":"`+password+`","name":"t"}`))
		r.Header.Set("Content-Type", "application/json")
		r.RemoteAddr = remote
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatal(remote, w.Code)
		}
	}
	r := httptest.NewRequest("GET", "/health", nil)
	r.RemoteAddr = "192.168.0.5:1"
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal("health")
	}
	r.RemoteAddr = "172.30.0.2:1"
	r.Header.Set("CF-Connecting-IP", "203.0.113.9")
	if s.clientIP(r) != "203.0.113.9" {
		t.Fatal("proxy header ignored")
	}
	r.RemoteAddr = "192.168.0.5:1"
	if s.clientIP(r) != "192.168.0.5" {
		t.Fatal("spoofable client ip")
	}
}

// browser calls the web API the way the UI does.
func browser(t *testing.T, base string) func(method, route, body string) (int, string) {
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	return func(method, route, body string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(method, base+"/api/web/"+route, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(webHeader, "1")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
}

func TestWebAPIAndLogs(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	srv, h := start(t)
	web := browser(t, h.URL)
	ok := func(method, route, body string) string {
		t.Helper()
		status, out := web(method, route, body)
		if status != 200 {
			t.Fatal(method, route, status, out)
		}
		return out
	}
	signIn := `{"username":"alice","password":"` + password + `"}`
	if status, _ := web("GET", "tree", ""); status != 401 {
		t.Fatal("tree without login", status)
	}
	// Without the custom header, a cross-site form cannot reach the API.
	if status, _ := send(t, "POST", h.URL+"/api/web/login", "", signIn); status != 401 {
		t.Fatal("login without header", status)
	}
	ok("POST", "login", signIn)
	ok("GET", "session", "")

	ok("POST", "folder", `{"path":"app"}`)
	ok("PUT", "file", `{"path":"app/n.md","content":"- [ ] one\n"}`)
	ok("PUT", "file", `{"path":"app/index.md","content":"[n](/app/n.md)\n"}`)
	if status, _ := web("PUT", "file", `{"path":"app/n.md","content":"x","version":999}`); status != 409 {
		t.Fatal("stale write", status)
	}
	ok("POST", "move", `{"from":"app/n.md","to":"app/m.md"}`)
	if !strings.Contains(ok("GET", "file?path=app/index.md", ""), "/app/m.md") {
		t.Fatal("link not updated")
	}
	if status, _ := web("POST", "move", `{"from":"app/m.md","to":"app/index.md"}`); status == 200 {
		t.Fatal("rename over a file")
	}
	const value = "<b>very-secret-value</b>"
	if _, err := srv.app.ExecArgs(context.Background(), []string{"project", "create", "/app", "An app"}, nil, "t"); err != nil {
		t.Fatal(err)
	}
	if tree := ok("GET", "tree", ""); strings.Contains(tree, "project.json") || !strings.Contains(tree, "app/m.md") {
		t.Fatal("web tree", tree)
	}
	ok("PUT", "vault", `{"name":"tok","description":"d","value":"`+value+`"}`)
	if strings.Contains(ok("GET", "vault", ""), "very-secret") {
		t.Fatal("list shows values")
	}
	if !strings.Contains(ok("POST", "vault/reveal", `{"name":"tok"}`), "very-secret") {
		t.Fatal("reveal")
	}
	if status, _ := web("POST", "agent", `{"name":"bot","password":"wrong password!"}`); status != 403 {
		t.Fatal("agent with wrong password", status)
	}
	var agent struct{ Token string }
	json.Unmarshal([]byte(ok("POST", "agent", `{"name":"bot","password":"`+password+`"}`)), &agent)
	if status, _ := send(t, "GET", h.URL+"/api/tokens", agent.Token, ""); status != 200 {
		t.Fatal("new agent token", status)
	}
	if status, _ := web("POST", "agent/revoke", `{"id":0}`); status == 200 {
		t.Fatal("revoke all by id 0")
	}
	if !strings.Contains(ok("GET", "devices", ""), `"current":true`) {
		t.Fatal("device list")
	}

	other := browser(t, h.URL)
	if status, _ := other("POST", "login", signIn); status != 200 {
		t.Fatal(status)
	}
	// Changing the password ends other sessions, not this one.
	ok("POST", "password", `{"current":"`+password+`","new":"another password 1"}`)
	if status, _ := other("GET", "tree", ""); status != 401 {
		t.Fatal("session survived password change", status)
	}
	ok("GET", "tree", "")
	ok("POST", "logout", "{}")
	if status, _ := web("GET", "tree", ""); status != 401 {
		t.Fatal("logout", status)
	}
	for _, leak := range []string{"very-secret", password, agent.Token, "app/tok", "app/m.md"} {
		if strings.Contains(logs.String(), leak) {
			t.Fatal("logs contain", leak)
		}
	}
}

// Slow anonymous uploads must not keep authenticated calls or health out.
func TestSlowAnonymousRequests(t *testing.T) {
	_, h := start(t)
	_, token := login(t, h.URL, password)
	var conns []net.Conn
	for range maxInFlight + maxLogins + 4 {
		c, err := net.Dial("tcp", strings.TrimPrefix(h.URL, "http://"))
		if err != nil {
			t.Fatal(err)
		}
		conns = append(conns, c)
		io.WriteString(c, "POST /api/login HTTP/1.1\r\nHost: x\r\nContent-Type: application/json\r\nContent-Length: 100\r\n\r\n{")
	}
	defer func() {
		for _, c := range conns {
			c.Close()
		}
	}()
	time.Sleep(200 * time.Millisecond)
	for _, path := range []string{"/health", "/api/tokens"} {
		if status, _ := send(t, "GET", h.URL+path, token, ""); status != 200 {
			t.Fatal(path, status)
		}
	}
	if status, _ := login(t, h.URL, password); status != 200 {
		t.Fatal("login blocked", status)
	}
}

func TestKnownSourceSkipsGlobalLock(t *testing.T) {
	l := auth.NewLimiter()
	l.Attempt("198.51.100.1")
	l.Success("198.51.100.1")
	for i := range 100 {
		l.Attempt(netip.AddrFrom4([4]byte{10, 0, byte(i), 1}).String())
	}
	if l.Attempt("203.0.113.1") || !l.Attempt("198.51.100.1") {
		t.Fatal("global lock misapplied")
	}
}

func TestPlainHTTPAtEdgeRefused(t *testing.T) {
	s, _ := start(t)
	s.cfg.Proxy = netip.MustParseAddr("172.30.0.2")
	r := httptest.NewRequest("POST", "/api/login", nil)
	r.RemoteAddr = "172.30.0.2:1"
	r.Header.Set("X-Forwarded-Proto", "http")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}

func TestMissingFieldsChangeNothing(t *testing.T) {
	_, h := start(t)
	_, token := login(t, h.URL, password)
	tool(t, h.URL, token, "write", map[string]any{"path": "/a.md", "content": "keep me"})
	for name, args := range map[string]map[string]any{
		"write": {"path": "/b.md"},
		"edit":  {"path": "/a.md", "old": "keep me"},
	} {
		if text, failed := tool(t, h.URL, token, name, args); !failed || !strings.Contains(text, "required") {
			t.Fatal(name, text)
		}
		if status, body := send(t, "POST", h.URL+"/api/"+name, token, `{"path":"/a.md","old":"keep me","version":1}`); name == "edit" && status != 422 {
			t.Fatal(name, status, body)
		}
	}
	if text, _ := tool(t, h.URL, token, "read", map[string]any{"command": "cat /a.md"}); !strings.Contains(text, "keep me") {
		t.Fatal(text)
	}
}
