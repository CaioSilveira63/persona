package server

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func postForm(t *testing.T, target string, form url.Values) (int, map[string]any) {
	t.Helper()
	res, err := http.PostForm(target, form)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out := map[string]any{}
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func approve(t *testing.T, base, pass string, fields map[string]string) (int, string) {
	t.Helper()
	fields["username"], fields["password"] = "alice", pass
	body, _ := json.Marshal(fields)
	req, _ := http.NewRequest("POST", base+"/oauth/approve", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(webHeader, "1")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	var r struct{ Redirect string }
	json.Unmarshal(b, &r)
	return res.StatusCode, r.Redirect
}

func TestOAuth(t *testing.T) {
	s, h := start(t)

	res, err := http.Post(h.URL+"/mcp", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	want := `Bearer resource_metadata="` + h.URL + `/.well-known/oauth-protected-resource/mcp"`
	if res.StatusCode != 401 || res.Header.Get("WWW-Authenticate") != want {
		t.Fatalf("challenge: %d %q", res.StatusCode, res.Header.Get("WWW-Authenticate"))
	}
	if status, body := send(t, "GET", h.URL+"/.well-known/oauth-authorization-server", "", ""); status != 200 ||
		!strings.Contains(body, `"S256"`) {
		t.Fatal("metadata", status, body)
	}

	for _, bad := range []string{"http://evil.example/cb", "javascript:alert(1)", "https://a@b.example/cb"} {
		if status, _ := send(t, "POST", h.URL+"/oauth/register", "", `{"redirect_uris":["`+bad+`"]}`); status != 400 {
			t.Fatal("registered", bad)
		}
	}
	status, body := send(t, "POST", h.URL+"/oauth/register", "",
		`{"client_name":"Claude","redirect_uris":["http://localhost/callback"],"scope":"x"}`)
	var client struct {
		ID string `json:"client_id"`
	}
	json.Unmarshal([]byte(body), &client)
	if status != 201 || client.ID == "" {
		t.Fatal("register", status, body)
	}

	verifier := strings.Repeat("v", 43)
	sum := sha256.Sum256([]byte(verifier))
	redirect := "http://localhost:5555/callback"
	fields := func() map[string]string {
		return map[string]string{"client_id": client.ID, "redirect_uri": redirect, "response_type": "code",
			"code_challenge": base64.RawURLEncoding.EncodeToString(sum[:]), "code_challenge_method": "S256",
			"state": "xyz", "resource": h.URL + "/mcp", "name": "Claude"}
	}
	if status, _ := approve(t, h.URL, "wrong password!!", fields()); status != 403 {
		t.Fatal("wrong password", status)
	}
	other := fields()
	other["redirect_uri"] = "https://evil.example/callback"
	if status, _ := approve(t, h.URL, password, other); status != 400 {
		t.Fatal("foreign redirect", status)
	}
	code := func() string {
		status, to := approve(t, h.URL, password, fields())
		u, err := url.Parse(to)
		if status != 200 || err != nil || u.Query().Get("state") != "xyz" || u.Query().Get("iss") != h.URL {
			t.Fatal("approve", status, to)
		}
		return u.Query().Get("code")
	}
	exchange := func(code, verifier string) (int, map[string]any) {
		return postForm(t, h.URL+"/oauth/token", url.Values{"grant_type": {"authorization_code"}, "code": {code},
			"client_id": {client.ID}, "redirect_uri": {redirect}, "code_verifier": {verifier}})
	}
	if status, _ := exchange(code(), strings.Repeat("w", 43)); status != 400 {
		t.Fatal("wrong verifier")
	}
	once := code()
	status, tokens := exchange(once, verifier)
	if status != 200 {
		t.Fatal("exchange", status, tokens)
	}
	if status, _ := exchange(once, verifier); status != 400 {
		t.Fatal("code used twice")
	}
	access, refresh := tokens["access_token"].(string), tokens["refresh_token"].(string)

	if out, isErr := tool(t, h.URL, access, "write", map[string]any{"path": "/p/a.md", "content": "one"}); isErr {
		t.Fatal(out)
	}
	if out, isErr := tool(t, h.URL, access, "write", map[string]any{"path": "/p/a.md", "content": "two", "version": 2}); isErr {
		t.Log(out)
	}
	if status, _ := send(t, "GET", h.URL+"/api/export", access, ""); status != 401 {
		t.Fatal("an app token must only reach /mcp", status)
	}

	refreshWith := func(token string) (int, map[string]any) {
		return postForm(t, h.URL+"/oauth/token", url.Values{"grant_type": {"refresh_token"},
			"refresh_token": {token}, "client_id": {client.ID}})
	}
	now := time.Now()
	s.store.Now = func() time.Time { return now.Add(2 * accessLife) }
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	if status, _ := send(t, "POST", h.URL+"/mcp", access, ping); status != 401 {
		t.Fatal("expired access token", status)
	}
	status, next := refreshWith(refresh)
	if status != 200 {
		t.Fatal("refresh", status, next)
	}
	if status, _ := refreshWith(refresh); status != 400 {
		t.Fatal("refresh token used twice")
	}
	if status, _ := send(t, "POST", h.URL+"/mcp", next["access_token"].(string), ping); status != 200 {
		t.Fatal("new access token", status)
	}

	list, err := s.store.Tokens(t.Context())
	if err != nil || len(list) != 1 || list[0].Name != "Claude" || !list[0].App {
		t.Fatal("connections", list, err)
	}
	s.store.RevokeToken(t.Context(), list[0].ID)
	if status, _ := refreshWith(next["refresh_token"].(string)); status != 400 {
		t.Fatal("refresh after revoke")
	}
}
