package server

import (
	"net/http"
	"strconv"
	"time"

	"github.com/CaioSilveira63/persona/internal/auth"
)

type webDevice struct {
	ID       int64     `json:"id"`
	Label    string    `json:"label"`
	Created  time.Time `json:"created"`
	LastUsed time.Time `json:"last_used"`
	Current  bool      `json:"current"`
}

// webDevices lists signed-in browsers and token connections (agents and CLIs).
func (s *Server) webDevices(w http.ResponseWriter, r *http.Request, current int64) {
	devices, err := s.store.Devices(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	tokens, err := s.store.Tokens(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	d, agents := []webDevice{}, []TokenInfo{}
	for _, x := range devices {
		d = append(d, webDevice{x.ID, x.Label, x.Created, x.LastUsed, x.ID == current})
	}
	for _, t := range tokens {
		agents = append(agents, TokenInfo{ID: t.ID, Name: t.Name, Created: t.Created, Expires: t.Expires, LastUsed: t.LastUsed, App: t.App})
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": d, "agents": agents})
}

type idArgs struct {
	ID int64 `json:"id"`
}

func (s *Server) webDeviceRevoke(w http.ResponseWriter, r *http.Request, _ int64) {
	var req idArgs
	if !readJSON(w, r, &req) {
		return
	}
	found, err := s.store.RemoveDevice(r.Context(), req.ID)
	if err == nil && found {
		err = s.store.Audit(r.Context(), webConn, "device.revoke", strconv.FormatInt(req.ID, 10))
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, Reply{})
}

func (s *Server) webAgentRevoke(w http.ResponseWriter, r *http.Request, _ int64) {
	var req idArgs
	if !readJSON(w, r, &req) {
		return
	}
	if req.ID < 1 { // 0 would revoke every connection
		writeJSON(w, http.StatusBadRequest, Reply{Error: "bad id"})
		return
	}
	s.revoke(w, r, webConn, req.ID)
}

// webAgentCreate makes a connection token. It asks for the password again, as a
// token outlives the browser that created it.
func (s *Server) webAgentCreate(w http.ResponseWriter, r *http.Request, _ int64) {
	var req struct {
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	user, _, _, err := s.store.User(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	if !s.passwordOK(w, r, user, req.Password) {
		return
	}
	if err := ValidTokenRequest(req.Name, DefaultTTL); err != nil {
		fail(w, err)
		return
	}
	token, hash, err := auth.NewToken()
	if err != nil {
		serverError(w, err)
		return
	}
	id, err := s.store.AddToken(r.Context(), req.Name, hash, DefaultTTL)
	if err != nil {
		fail(w, err)
		return
	}
	if err := s.store.Audit(r.Context(), webConn, "token.create", strconv.FormatInt(id, 10)); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token, "url": s.cfg.BaseURL + "/mcp"})
}

func (s *Server) webExport(w http.ResponseWriter, r *http.Request, _ int64) {
	s.apiExport(w, r, webConn)
}
