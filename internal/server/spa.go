package server

import (
	"compress/gzip"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/CaioSilveira63/persona/internal/webui"
)

const uiPolicy = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"font-src 'self' data:; connect-src 'self'; manifest-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

// uiRoute reports whether p is a screen of the web UI, drawn by index.html.
func uiRoute(p string) bool {
	switch p {
	case "/", "/vault", "/settings", "/projects", "/setup", "/oauth/authorize":
		return true
	}
	return strings.HasPrefix(p, "/f/") || strings.HasPrefix(p, "/p/") || strings.HasPrefix(p, "/reveal/")
}

func uiAsset(p string) bool {
	switch p {
	case "/favicon.svg", "/icon.svg", "/manifest.webmanifest":
		return true
	}
	return strings.HasPrefix(p, "/assets/")
}

var uiTypes = map[string]string{
	".html":        "text/html; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".svg":         "image/svg+xml",
	".woff2":       "font/woff2",
	".webmanifest": "application/manifest+json",
}

// ui serves the static files of the web UI. They hold no user data, so they
// need no login. Text files are embedded compressed and sent as they are.
func (s *Server) ui(w http.ResponseWriter, r *http.Request) {
	if !uiAsset(r.URL.Path) && s.redirectUI(w, r) {
		return
	}
	name := "index.html"
	if uiAsset(r.URL.Path) {
		name = path.Clean(r.URL.Path)[1:]
	}
	kind := uiTypes[path.Ext(name)]
	file, compressed, err := webui.Open(name)
	if err != nil || kind == "" {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	h := w.Header()
	h.Set("Content-Type", kind)
	h.Set("Content-Security-Policy", uiPolicy)
	if strings.HasPrefix(r.URL.Path, "/assets/") {
		h.Set("Cache-Control", "public, max-age=31536000, immutable") // names carry a hash
	}
	var body io.Reader = file
	if compressed {
		h.Set("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			h.Set("Content-Encoding", "gzip")
		} else if body, err = gzip.NewReader(file); err != nil {
			serverError(w, err)
			return
		}
	}
	if info, err := file.Stat(); err == nil && body == io.Reader(file) {
		h.Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	}
	io.Copy(w, body)
}
