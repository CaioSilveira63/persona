package server

import (
	"net/http"
	"strings"

	"github.com/CaioSilveira63/persona/internal/auth"
)

// webConn is how changes made in the browser appear in history and audit.
const webConn = "web"

type webHandler func(w http.ResponseWriter, r *http.Request, device int64)

// web serves /api/web/, the API of the browser UI, authenticated by a device
// cookie instead of a connection token.
func (s *Server) web(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get(webHeader) != "1" || !s.sameOrigin(r) {
		unauthorized(w)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/api/web/")
	if name == "login" && r.Method == http.MethodPost {
		s.withLoginBody(w, r, s.webLogin)
		return
	}
	if name == "setup" && r.Method == http.MethodPost {
		s.withLoginBody(w, r, s.webSetup)
		return
	}
	cookie := s.cookie(r)
	if cookie == "" {
		unauthorized(w)
		return
	}
	device, ok, err := s.store.UseDevice(r.Context(), auth.HashToken(cookie))
	if err != nil {
		serverError(w, err)
		return
	}
	handler := s.webRoutes()[r.Method+" "+name]
	if !ok || handler == nil {
		unauthorized(w)
		return
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		http.Error(w, "busy", http.StatusServiceUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	handler(w, r, device)
}

func (s *Server) webRoutes() map[string]webHandler {
	return map[string]webHandler{
		"GET session":        s.webSession,
		"POST logout":        s.webLogout,
		"GET tree":           s.webTree,
		"GET projects":       s.webProjects,
		"GET file":           s.webFile,
		"PUT file":           s.webSave,
		"POST folder":        s.webMkdir,
		"POST move":          s.webMove,
		"POST delete":        s.webDelete,
		"GET history":        s.webHistory,
		"GET version":        s.webVersion,
		"POST restore":       s.webRestore,
		"GET vault":          s.webVault,
		"PUT vault":          s.webVaultSet,
		"POST vault/reveal":  s.webVaultReveal,
		"POST vault/delete":  s.webVaultDelete,
		"GET devices":        s.webDevices,
		"POST device/revoke": s.webDeviceRevoke,
		"POST agent/revoke":  s.webAgentRevoke,
		"POST agent":         s.hashing(s.webAgentCreate),
		"POST password":      s.hashing(s.webPassword),
		"GET export":         s.webExport,
	}
}

// hashing bounds how many password hashes run at once, as each takes memory.
func (s *Server) hashing(next webHandler) webHandler {
	return func(w http.ResponseWriter, r *http.Request, device int64) {
		select {
		case s.logins <- struct{}{}:
			defer func() { <-s.logins }()
			next(w, r, device)
		default:
			http.Error(w, "busy", http.StatusServiceUnavailable)
		}
	}
}

// fail answers a request the user can correct. Stale versions are 409, so the
// UI can offer to reload.
func fail(w http.ResponseWriter, err error) {
	status := http.StatusUnprocessableEntity
	if strings.Contains(err.Error(), "not the version you gave") {
		status = http.StatusConflict
	}
	writeJSON(w, status, Reply{Error: err.Error()})
}
