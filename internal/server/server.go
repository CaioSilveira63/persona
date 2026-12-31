// Package server exposes Persona over HTTP: MCP, the CLI API and the web UI.
package server

import (
	"bytes"
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/CaioSilveira63/persona/internal/auth"
	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/store"
)

const (
	maxBody      = 1 << 20
	maxSmallBody = 4 << 10
	maxInFlight  = 32
	maxLogins    = 8
	loginRead    = 5 * time.Second
)

// Config selects how the server is exposed.
type Config struct {
	BaseURL string // public URL, used in links and origin checks
	// Proxy is the address of the reverse proxy whose CF-Connecting-IP header is
	// trusted. When RequireProxy is set, other peers only get the health check.
	Proxy        netip.Addr
	RequireProxy bool
	// SetupCode lets its holder create the user, while there is none.
	SetupCode string
	// WorkDir holds uploads and backups while they are being made. It is emptied
	// at the start.
	WorkDir string
	// Context ends what outlasts a request, such as a restore.
	Context context.Context
}

// Server handles every request.
type Server struct {
	cfg     Config
	app     *commands.App
	store   *store.Store
	limiter *auth.Limiter
	slots   chan struct{} // authenticated requests
	logins  chan struct{} // password checks
	oauth   chan struct{} // anonymous OAuth requests
	codes   *authCodes
	uploads *uploads
	making  sync.Mutex // one backup at a time
	ready   prepared
	restore restoring
}

// normalURL writes the public URL as browsers write an Origin: lowercase, and
// without the default port.
func normalURL(raw string) string {
	raw = strings.TrimRight(raw, "/")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	u.Host = strings.ToLower(u.Host)
	switch u.Scheme { // Parse lowercases it
	case "http":
		u.Host = strings.TrimSuffix(u.Host, ":80")
	case "https":
		u.Host = strings.TrimSuffix(u.Host, ":443")
	}
	return u.String()
}

// New builds the server.
func New(app *commands.App, cfg Config) *Server {
	if cfg.Context == nil {
		cfg.Context = context.Background()
	}
	cfg.BaseURL = normalURL(cfg.BaseURL)
	app.BaseURL = cfg.BaseURL
	return &Server{cfg: cfg, app: app, store: app.Store, limiter: auth.NewLimiter(),
		slots: make(chan struct{}, maxInFlight), logins: make(chan struct{}, maxLogins),
		oauth: make(chan struct{}, maxLogins), codes: newAuthCodes(), uploads: newUploads(cfg.WorkDir)}
}

// HTTPServer returns a server with bounded timeouts.
func (s *Server) HTTPServer(addr string) *http.Server {
	return &http.Server{
		Addr: addr, Handler: s,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
		MaxHeaderBytes: 16 << 10,
	}
}

type recorder struct {
	http.ResponseWriter
	status int
}

// Unwrap lets http.ResponseController reach the connection.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (r *recorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// ServeHTTP applies the limits and headers common to every route. Logs carry no
// paths with names, headers or bodies.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec := &recorder{ResponseWriter: w, status: http.StatusOK}
	start := time.Now()
	h := rec.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	h.Set("Strict-Transport-Security", "max-age=31536000")

	s.route(rec, r)
	if r.URL.Path != "/health" {
		log.Printf("%s %s %d %s", method(r), route(r.URL.Path), rec.status, time.Since(start).Round(time.Millisecond))
	}
}

func method(r *http.Request) string {
	switch r.Method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodHead:
		return r.Method
	}
	return "OTHER"
}

// route maps a path to a fixed label, so logs never contain client text.
func route(path string) string {
	switch {
	case strings.HasPrefix(path, "/api/tokens/"):
		return "/api/tokens/{id}"
	case strings.HasPrefix(path, "/api/web/"):
		return "/api/web"
	case uiRoute(path) || uiAsset(path):
		return "ui"
	case strings.HasPrefix(path, "/.well-known/"):
		return "/.well-known"
	}
	switch path {
	case "/mcp", "/oauth/register", "/oauth/token", "/oauth/approve", "/api/login", "/api/logout", "/api/exec", "/api/write", "/api/edit", "/api/secret", "/api/export", "/api/tokens", "/api/upload", "/api/file", "/api/backup":
		return path
	}
	return "other"
}

func peer(r *http.Request) netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	a, _ := netip.ParseAddr(host)
	return a.Unmap()
}

// clientIP is the address login limits apply to.
func (s *Server) clientIP(r *http.Request) string {
	p := peer(r)
	if s.cfg.Proxy.IsValid() && p == s.cfg.Proxy {
		if a, err := netip.ParseAddr(r.Header.Get("CF-Connecting-IP")); err == nil {
			return a.String()
		}
	}
	return p.String()
}

func unauthorized(w http.ResponseWriter) {
	if w.Header().Get("WWW-Authenticate") == "" {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/health" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		w.Write([]byte("ok\n"))
		return
	}
	p := peer(r)
	if s.cfg.RequireProxy && p != s.cfg.Proxy && !p.IsLoopback() {
		unauthorized(w)
		return
	}
	// The tunnel also accepts plain HTTP at the edge; never serve it.
	if p == s.cfg.Proxy && r.Header.Get("X-Forwarded-Proto") == "http" {
		http.Error(w, "use https", http.StatusForbidden)
		return
	}
	switch {
	case path == "/api/login" && r.Method == http.MethodPost:
		s.withLoginBody(w, r, s.apiLogin)
	case strings.HasPrefix(path, "/api/web/"):
		s.web(w, r)
	case s.oauthRoute(w, r):
	case (r.Method == http.MethodGet || r.Method == http.MethodHead) && (uiRoute(path) || uiAsset(path)):
		s.ui(w, r)
	default:
		s.authenticated(w, r)
	}
}

// authenticated serves everything that needs a connection token. Unknown paths
// answer exactly like a missing token.
func (s *Server) authenticated(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/mcp" {
		// Tells MCP clients where to sign in.
		w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+s.cfg.BaseURL+resourceMetadata+`/mcp"`)
	}
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		unauthorized(w)
		return
	}
	t, ok, err := s.store.UseToken(r.Context(), auth.HashToken(token))
	if err != nil {
		serverError(w, err)
		return
	}
	// An app that signed in gets MCP only, the resource it asked for.
	if !ok || (t.App && r.URL.Path != "/mcp") {
		unauthorized(w)
		return
	}
	w.Header().Del("WWW-Authenticate")
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		http.Error(w, "busy", http.StatusServiceUnavailable)
		return
	}
	conn := t.Name
	path, method := r.URL.Path, r.Method
	if path == "/api/upload" && method == http.MethodPut {
		s.uploadPiece(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	switch {
	case path == "/api/upload" && method == http.MethodPost:
		s.uploadStart(w, r)
	case path == "/api/upload" && method == http.MethodDelete:
		s.uploadCancel(w, r)
	case path == "/api/file" && method == http.MethodPut:
		s.putFile(w, r, conn)
	case path == "/api/file" && method == http.MethodGet:
		s.sendFile(w, r)
	case path == "/api/backup" && method == http.MethodGet:
		s.apiBackup(w, r, conn)
	case path == "/mcp":
		s.mcp(w, r, conn)
	case path == "/api/exec" && method == http.MethodPost:
		s.apiExec(w, r, conn)
	case path == "/api/write" && method == http.MethodPost:
		s.apiWrite(w, r, conn)
	case path == "/api/edit" && method == http.MethodPost:
		s.apiEdit(w, r, conn)
	case path == "/api/secret" && method == http.MethodPost:
		s.apiSecret(w, r, conn)
	case path == "/api/export" && method == http.MethodGet:
		s.export(w, r, conn)
	case path == "/api/tokens" && method == http.MethodGet:
		s.apiTokens(w, r, t.ID)
	case strings.HasPrefix(path, "/api/tokens/") && method == http.MethodDelete:
		s.apiRevoke(w, r, conn, strings.TrimPrefix(path, "/api/tokens/"))
	case path == "/api/logout" && method == http.MethodPost:
		s.apiLogout(w, r, conn, t.ID)
	default:
		http.NotFound(w, r)
	}
}

// withLoginBody reads a small body under a short deadline before taking one of
// the few login slots, so slow anonymous clients cannot hold any.
func (s *Server) withLoginBody(w http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
	s.withSmallBody(w, r, s.logins, next)
}

func (s *Server) withSmallBody(w http.ResponseWriter, r *http.Request, slots chan struct{}, next http.HandlerFunc) {
	control := http.NewResponseController(w)
	control.SetReadDeadline(time.Now().Add(loginRead)) // unsupported only in tests
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSmallBody))
	if err != nil {
		log.Printf("small body rejected on %s: %v", route(r.URL.Path), err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	control.SetReadDeadline(time.Time{})
	r.Body = io.NopCloser(bytes.NewReader(body))
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
		next(w, r)
	default:
		http.Error(w, "busy", http.StatusServiceUnavailable)
	}
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("internal error: %v", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
