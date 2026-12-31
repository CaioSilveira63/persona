package server

import (
	"crypto/subtle"
	"net/http"
	"net/netip"
	"net/url"
	"strings"

	"github.com/CaioSilveira63/persona/internal/auth"
	"github.com/CaioSilveira63/persona/internal/backup"
)

const maxUsername = 64

// webSetup creates the user on the first visit. It takes the setup code, which
// only whoever runs the server has, and works once.
func (s *Server) webSetup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code     string `json:"code"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	ip := s.clientIP(r)
	if !s.limiter.Attempt(ip) {
		writeJSON(w, http.StatusTooManyRequests, Reply{Error: errLocked.Error()})
		return
	}
	if s.cfg.SetupCode == "" || subtle.ConstantTimeCompare([]byte(req.Code), []byte(s.cfg.SetupCode)) != 1 {
		writeJSON(w, http.StatusForbidden, Reply{Error: "this setup link is not valid; open the one Persona showed when it was installed"})
		return
	}
	s.limiter.Success(ip)
	name := strings.TrimSpace(req.Username)
	if name == "" || len(name) > maxUsername {
		writeJSON(w, http.StatusUnprocessableEntity, Reply{Error: "choose a username of up to 64 characters"})
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		fail(w, err)
		return
	}
	key, err := backup.NewKey(req.Password)
	if err != nil {
		serverError(w, err)
		return
	}
	created, err := s.store.CreateUser(r.Context(), name, hash, key)
	if err != nil {
		serverError(w, err)
		return
	}
	if !created {
		writeJSON(w, http.StatusConflict, Reply{Error: "Persona already has its user; sign in instead"})
		return
	}
	if err = s.store.Audit(r.Context(), webConn, "user.set", name); err == nil {
		err = s.signIn(w, r)
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, Reply{})
}

// redirectUI sends the browser to the screen or address that works: setup
// before there is a user, and localhost instead of the same computer's IP.
func (s *Server) redirectUI(w http.ResponseWriter, r *http.Request) (done bool) {
	if base, err := url.Parse(s.cfg.BaseURL); err == nil && base.Hostname() == "localhost" {
		if asked, err := netip.ParseAddrPort(r.Host); err == nil && asked.Addr().IsLoopback() {
			http.Redirect(w, r, s.cfg.BaseURL+r.URL.RequestURI(), http.StatusFound)
			return true
		}
	}
	if r.URL.Path != "/" && r.URL.Path != "/setup" {
		return false
	}
	_, _, ready, err := s.store.User(r.Context())
	if err != nil {
		serverError(w, err)
		return true
	}
	if ready == (r.URL.Path == "/") {
		return false
	}
	target := "/setup"
	if ready {
		target = "/"
	}
	http.Redirect(w, r, target, http.StatusFound)
	return true
}
