package server

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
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

// ui serves the static files of the web UI. They hold no user data, so they
// need no login.
func (s *Server) ui(w http.ResponseWriter, r *http.Request) {
	if !uiAsset(r.URL.Path) && s.redirectUI(w, r) {
		return
	}
	name := "index.html"
	if uiAsset(r.URL.Path) {
		name = path.Clean(r.URL.Path)[1:]
	}
	data, err := fs.ReadFile(webui.Files(), name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	kind := mime.TypeByExtension(path.Ext(name))
	switch path.Ext(name) {
	case ".webmanifest":
		kind = "application/manifest+json"
	case ".woff2":
		kind = "font/woff2"
	}
	h.Set("Content-Type", kind)
	h.Set("Content-Security-Policy", uiPolicy)
	if strings.HasPrefix(r.URL.Path, "/assets/") {
		h.Set("Cache-Control", "public, max-age=31536000, immutable") // names carry a hash
	}
	w.Write(data)
}
