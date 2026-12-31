package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"
)

type page struct {
	t    *testing.T
	c    *http.Client
	base string
}

func (p page) do(method, route string, body []byte, headers ...string) (*http.Response, string) {
	p.t.Helper()
	req, _ := http.NewRequest(method, p.base+"/api/web/"+route, bytes.NewReader(body))
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := p.c.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	return res, string(data)
}

func (p page) call(method, route string, in, out any) {
	p.t.Helper()
	body, _ := json.Marshal(in)
	res, data := p.do(method, route, body, webHeader, "1", "Content-Type", "application/json")
	if res.StatusCode != 200 {
		p.t.Fatal(method, route, res.StatusCode, data)
	}
	if out != nil {
		if err := json.Unmarshal([]byte(data), out); err != nil {
			p.t.Fatal(err, data)
		}
	}
}

func (p page) upload(content string) string {
	p.t.Helper()
	var started struct{ ID string }
	p.call("POST", "upload", map[string]int{"size": len(content)}, &started)
	half := len(content) / 2
	for _, x := range []struct{ at, piece string }{{"0", content[:half]}, {"0", content[:half]}, {itoa(half), content[half:]}} {
		if res, data := p.do("PUT", "upload?at="+x.at, []byte(x.piece), webHeader, "1", uploadHeader, started.ID); res.StatusCode != 200 {
			p.t.Fatal(res.StatusCode, data)
		}
	}
	return started.ID
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func signedIn(t *testing.T) page {
	_, h := start(t)
	jar, _ := cookiejar.New(nil)
	p := page{t, &http.Client{Jar: jar}, h.URL}
	p.call("POST", "login", map[string]string{"username": "alice", "password": password}, nil)
	return p
}

// Only images and PDFs are shown; what could run in the page is downloaded.
func TestWebFiles(t *testing.T) {
	p := signedIn(t)
	for _, x := range []struct{ name, content, kind, how string }{
		{"a.png", "\x89PNG\r\n\x1a\nxx", "image/png", "inline"},
		{"a.pdf", "%PDF-1.4 xx", "application/pdf", "inline"},
		{"b.png", "<html><script>alert(1)</script>", "application/octet-stream", "attachment"},
		{"c.svg", `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`, "application/octet-stream", "attachment"},
	} {
		p.call("PUT", "stored", map[string]any{"path": "d/" + x.name, "upload": p.upload(x.content)}, nil)
		res, got := p.do("GET", "stored?path=d/"+x.name, nil)
		if res.StatusCode != 200 || got != x.content || res.Header.Get("Content-Type") != x.kind ||
			!strings.HasPrefix(res.Header.Get("Content-Disposition"), x.how) {
			t.Fatal(x.name, res.StatusCode, res.Header, got)
		}
	}
	if res, _ := p.do("GET", "stored?path=d/a.png", nil, "Sec-Fetch-Site", "cross-site"); res.StatusCode != 401 {
		t.Fatal("another site gets a file", res.StatusCode)
	}
	if res, _ := (page{t, http.DefaultClient, p.base}).do("GET", "stored?path=d/a.png", nil); res.StatusCode != 401 {
		t.Fatal("a file without signing in", res.StatusCode)
	}
	if res, _ := p.do("GET", "tree", nil); res.StatusCode != 401 {
		t.Fatal("the header is no longer required", res.StatusCode)
	}
}

func TestWebBackup(t *testing.T) {
	p := signedIn(t)
	p.call("PUT", "file", map[string]any{"path": "a.md", "content": "good"}, nil)
	p.call("POST", "backup", map[string]string{"parts": ""}, nil)
	res, file := p.do("GET", "backup", nil)
	if res.StatusCode != 200 || !strings.HasPrefix(file, "PERSONA BACKUP 1\n") {
		t.Fatal(res.StatusCode, len(file))
	}
	if res, _ := p.do("GET", "backup", nil); res.StatusCode != 404 {
		t.Fatal("a backup stayed on the server", res.StatusCode)
	}
	p.call("POST", "delete", map[string]string{"path": "a.md"}, nil)

	id := p.upload(file)
	var check struct{ Locked bool }
	if p.call("POST", "backup/check", map[string]string{"upload": id}, &check); !check.Locked {
		t.Fatal("no password asked")
	}
	p.call("POST", "backup/check", map[string]string{"upload": id, "password": password}, nil)
	p.call("POST", "backup/restore", map[string]any{"upload": id, "password": password, "parts": map[string]bool{"notes": true}}, nil)
	var status struct {
		Running, Done bool
		Error         string
	}
	for i := 0; i < 100 && !status.Done; i++ {
		time.Sleep(20 * time.Millisecond)
		if p.call("GET", "backup/status", nil, &status); status.Error != "" {
			t.Fatal(status.Error)
		}
	}
	var note struct{ Content string }
	if p.call("GET", "file?path=a.md", nil, &note); note.Content != "good" {
		t.Fatal(note)
	}
}
