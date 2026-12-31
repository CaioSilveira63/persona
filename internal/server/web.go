package server

import (
	"net/http"
	"strings"

	"github.com/CaioSilveira63/persona/internal/auth"
)

// webConn is how changes made in the browser appear in history and audit.
const webConn = "web"

type webHandler func(s *Server, w http.ResponseWriter, r *http.Request, device int64)

// web serves /api/web/, the API of the browser UI, authenticated by a device
// cookie instead of a connection token.
func (s *Server) web(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/web/")
	if !s.sameOrigin(r) || r.Header.Get(webHeader) != "1" && !linked(r, name) {
		unauthorized(w)
		return
	}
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
	handler := webRoutes[r.Method+" "+name]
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
	if r.Method != http.MethodPut || name != "upload" { // sets its own limit
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	}
	handler(s, w, r, device)
}

var webRoutes = map[string]webHandler{
	"GET session":         (*Server).webSession,
	"POST logout":         (*Server).webLogout,
	"GET tree":            (*Server).webTree,
	"GET file":            (*Server).webFile,
	"PUT file":            (*Server).webSave,
	"POST folder":         (*Server).webMkdir,
	"POST move":           (*Server).webMove,
	"POST delete":         (*Server).webDelete,
	"GET history":         (*Server).webHistory,
	"GET version":         (*Server).webVersion,
	"POST restore":        (*Server).webRestore,
	"GET vault":           (*Server).webVault,
	"PUT vault":           (*Server).webVaultSet,
	"POST vault/reveal":   (*Server).webVaultReveal,
	"POST vault/delete":   (*Server).webVaultDelete,
	"GET devices":         (*Server).webDevices,
	"POST device/revoke":  (*Server).webDeviceRevoke,
	"POST agent/revoke":   (*Server).webAgentRevoke,
	"POST agent":          hashing((*Server).webAgentCreate),
	"POST password":       hashing((*Server).webPassword),
	"GET export":          (*Server).webExport,
	"POST backup":         (*Server).webBackupMake,
	"GET backup":          (*Server).webBackup,
	"POST backup/check":   (*Server).webBackupCheck,
	"POST backup/restore": (*Server).webBackupRestore,
	"GET backup/status":   (*Server).webBackupStatus,
	"GET storage":         (*Server).webStorageInfo,
	"PUT storage":         (*Server).webStorageSet,
	"POST upload":         func(s *Server, w http.ResponseWriter, r *http.Request, _ int64) { s.uploadStart(w, r) },
	"PUT upload":          func(s *Server, w http.ResponseWriter, r *http.Request, _ int64) { s.uploadPiece(w, r) },
	"DELETE upload":       func(s *Server, w http.ResponseWriter, r *http.Request, _ int64) { s.uploadCancel(w, r) },
	"PUT stored":          func(s *Server, w http.ResponseWriter, r *http.Request, _ int64) { s.putFile(w, r, webConn) },
	"GET stored":          func(s *Server, w http.ResponseWriter, r *http.Request, _ int64) { s.sendFile(w, r) },
}

// linked reports whether the page may load this by address, as images and
// downloads are, without the header. They only read, and other sites get neither
// the cookie nor the answer.
func linked(r *http.Request, name string) bool {
	if r.Method != http.MethodGet || name != "stored" && name != "backup" && name != "export" {
		return false
	}
	site := r.Header.Get("Sec-Fetch-Site")
	return site == "" || site == "same-origin" || site == "none"
}

// hashing bounds how many password hashes run at once, as each takes memory.
func hashing(next webHandler) webHandler {
	return func(s *Server, w http.ResponseWriter, r *http.Request, device int64) {
		select {
		case s.logins <- struct{}{}:
			defer func() { <-s.logins }()
			next(s, w, r, device)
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
