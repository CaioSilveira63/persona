package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type listedProject struct {
	Path        string `json:"path"`
	Description string `json:"description"`
	Tasks       []struct {
		Title string `json:"title"`
	} `json:"tasks"`
	Error string `json:"error"`
}

func listProjects(t *testing.T, web func(string, string, string) (int, string)) []listedProject {
	t.Helper()
	status, body := web("GET", "tree", "")
	if status != 200 {
		t.Fatal("projects", status, body)
	}
	var out struct{ Projects []listedProject }
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err, body)
	}
	return out.Projects
}

func TestWebProjects(t *testing.T) {
	srv, h := start(t)
	web := browser(t, h.URL)
	ctx := context.Background()
	run := func(args ...string) {
		t.Helper()
		if _, err := srv.app.ExecArgs(ctx, args, nil, "t"); err != nil {
			t.Fatal(args, err)
		}
	}
	if status, _ := web("GET", "tree", ""); status != 401 {
		t.Fatal("projects without login", status)
	}
	if status, _ := web("POST", "login", `{"username":"alice","password":"`+password+`"}`); status != 200 {
		t.Fatal("login", status)
	}
	if status, body := web("GET", "tree", ""); status != 200 || !strings.Contains(body, `"projects":[]`) {
		t.Fatal("empty list", status, body)
	}

	run("project", "create", "/alpha", "Alpha")
	run("project", "task", "add", "/alpha", "First task")
	run("project", "create", "/beta", "Beta")
	if got := listProjects(t, web); len(got) != 2 || got[0].Path != "beta" || got[1].Path != "alpha" {
		t.Fatal("order after two projects", got)
	}
	run("project", "create", "/beta/inner", "Inner")
	run("project", "task", "add", "/beta/inner", "Nested task")
	got := listProjects(t, web)
	paths := make([]string, len(got))
	for i, p := range got {
		paths[i] = p.Path
	}
	if !slices.Equal(paths, []string{"beta/inner", "beta", "alpha"}) {
		t.Fatal("nested order", paths)
	}
	if got[0].Description != "Inner" || got[0].Tasks[0].Title != "Nested task" {
		t.Fatal("nested project", got[0])
	}
	if alpha := got[2]; alpha.Description != "Alpha" || len(alpha.Tasks) != 1 || alpha.Tasks[0].Title != "First task" {
		t.Fatal("alpha", alpha)
	}

	// A project.json that does not parse is listed with its error only.
	if err := srv.store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := srv.store.Put(ctx, tx, "broken/project.json", "{nope", "t", "test")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	status, body := web("GET", "tree", "")
	var raw struct{ Projects []map[string]any }
	if status != 200 || json.Unmarshal([]byte(body), &raw) != nil || len(raw.Projects) != 4 {
		t.Fatal("broken project", status, body)
	}
	broken := raw.Projects[0]
	if broken["path"] != "broken" || broken["error"] == "" || broken["updated"] == nil || len(broken) != 3 {
		t.Fatal("broken item", broken)
	}
}

// The UI pages serve index.html without a login, as /f/ pages do.
func TestProjectUIRoutes(t *testing.T) {
	_, h := start(t)
	get := func(target string) (int, string, string) {
		t.Helper()
		res, err := http.Get(h.URL + target)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, res.Header.Get("Content-Security-Policy"), string(b)
	}
	status, csp, want := get("/f/x")
	if status != 200 || csp == "" {
		t.Fatal("/f/x", status)
	}
	for _, p := range []string{"/projects", "/p/x"} {
		if status, got, body := get(p); status != 200 || got != csp || body != want {
			t.Fatal(p, status)
		}
	}
}

// A browser that already has the current revision gets no body, and every kind
// of change ends that.
func TestWebTreeSince(t *testing.T) {
	srv, h := start(t)
	web := browser(t, h.URL)
	web("POST", "login", `{"username":"alice","password":"`+password+`"}`)
	rev := func() string {
		t.Helper()
		_, body := web("GET", "tree", "")
		var out struct{ Rev json.Number }
		if err := json.Unmarshal([]byte(body), &out); err != nil {
			t.Fatal(err)
		}
		return out.Rev.String()
	}
	for _, args := range [][]string{{"mkdir", "/a"}, {"project", "create", "/a/p", "P"}, {"mv", "/a", "/b"}, {"rm", "-r", "/b"}} {
		before := rev()
		if status, body := web("GET", "tree?since="+before, ""); status != 204 || body != "" {
			t.Fatal("unchanged", status, body)
		}
		if _, err := srv.app.ExecArgs(t.Context(), args, nil, "t"); err != nil {
			t.Fatal(args, err)
		}
		if status, _ := web("GET", "tree?since="+before, ""); status != 200 {
			t.Fatal("after", args, status)
		}
	}
}
