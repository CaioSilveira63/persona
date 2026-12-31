package server

import (
	"errors"
	"net/http"

	"github.com/CaioSilveira63/persona/internal/auth"
	"github.com/CaioSilveira63/persona/internal/backup"
	"github.com/CaioSilveira63/persona/internal/store"
)

// passwordOK checks a password under the login limits and answers the failure.
func (s *Server) passwordOK(w http.ResponseWriter, r *http.Request, username, password string) bool {
	_, err := s.checkLogin(r.Context(), s.clientIP(r), username, password)
	switch {
	case err == nil:
		return true
	case errors.Is(err, errLocked):
		writeJSON(w, http.StatusTooManyRequests, Reply{Error: err.Error()})
	case errors.Is(err, errCredentials):
		// 403, not 401: a mistyped password must not look like a lost session.
		writeJSON(w, http.StatusForbidden, Reply{Error: err.Error()})
	default:
		serverError(w, err)
	}
	return false
}

func (s *Server) webLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &req) || !s.passwordOK(w, r, req.Username, req.Password) {
		return
	}
	if err := s.signIn(w, r); err != nil {
		serverError(w, err)
		return
	}
	if err := s.store.Audit(r.Context(), webConn, "device.login", deviceLabel(r.UserAgent())); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": req.Username})
}

// webSession confirms the login when the app loads and renews the cookie.
func (s *Server) webSession(w http.ResponseWriter, r *http.Request, _ int64) {
	name, _, _, err := s.store.User(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	s.setCookie(w, s.cookie(r), store.DeviceIdle)
	writeJSON(w, http.StatusOK, map[string]string{"username": name, "url": s.cfg.BaseURL})
}

func (s *Server) webLogout(w http.ResponseWriter, r *http.Request, device int64) {
	if _, err := s.store.RemoveDevice(r.Context(), device); err != nil {
		serverError(w, err)
		return
	}
	s.setCookie(w, "", 0)
	writeJSON(w, http.StatusOK, Reply{})
}

// webPassword changes the password. Like the administration command, it ends
// every other login and all connections.
func (s *Server) webPassword(w http.ResponseWriter, r *http.Request, _ int64) {
	var req struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	name, _, _, err := s.store.User(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	if !s.passwordOK(w, r, name, req.Current) {
		return
	}
	hash, err := auth.HashPassword(req.New)
	if err != nil {
		fail(w, err)
		return
	}
	key, err := backup.NewKey(req.New)
	if err != nil {
		serverError(w, err)
		return
	}
	if err = s.store.SetUser(r.Context(), name, hash, key); err == nil {
		_, err = s.store.RevokeToken(r.Context(), 0)
	}
	if err == nil {
		err = s.store.Audit(r.Context(), webConn, "user.set", name)
	}
	if err == nil {
		err = s.signIn(w, r)
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, Reply{})
}
