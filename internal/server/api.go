package server

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/CaioSilveira63/persona/internal/auth"
	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/vault"
)

const (
	// DefaultTTL applies to a connection that does not choose a lifetime.
	DefaultTTL = 90 * 24 * time.Hour
	// MaxTTL bounds any connection token.
	MaxTTL = 366 * 24 * time.Hour
)

var connName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._@-]{0,39}$`)

// ValidTokenRequest checks the name and lifetime of a new connection.
func ValidTokenRequest(name string, ttl time.Duration) error {
	if strings.EqualFold(name, "web") || strings.EqualFold(name, "server") {
		return errors.New("that connection name is reserved")
	}
	if !connName.MatchString(name) {
		return errors.New("connection name: 1-40 letters, digits, space . _ @ -")
	}
	if ttl < time.Minute || ttl > MaxTTL {
		return errors.New("lifetime must be between 1 minute and 366 days")
	}
	return nil
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/json" {
		http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
		return false
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || dec.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "bad request", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Reply is the result of a command over the API.
type Reply struct {
	Output string `json:"output"`
	Notes  string `json:"notes,omitempty"`
	Error  string `json:"error,omitempty"`
}

func reply(w http.ResponseWriter, res commands.Result, err error) {
	out := Reply{Output: res.Output, Notes: res.Notes}
	status := http.StatusOK
	if err != nil {
		out.Error, status = err.Error(), http.StatusUnprocessableEntity
	}
	writeJSON(w, status, out)
}

func (s *Server) apiLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Name     string `json:"name"`
		TTL      int64  `json:"ttl_seconds"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if _, err := s.checkLogin(r.Context(), s.clientIP(r), req.Username, req.Password); err != nil {
		switch {
		case errors.Is(err, errLocked):
			writeJSON(w, http.StatusTooManyRequests, Reply{Error: err.Error()})
		case errors.Is(err, errCredentials):
			writeJSON(w, http.StatusUnauthorized, Reply{Error: err.Error()})
		default:
			serverError(w, err)
		}
		return
	}
	ttl := DefaultTTL
	if req.TTL != 0 {
		ttl = time.Duration(req.TTL) * time.Second
	}
	if err := ValidTokenRequest(req.Name, ttl); err != nil {
		writeJSON(w, http.StatusBadRequest, Reply{Error: err.Error()})
		return
	}
	token, hash, err := auth.NewToken()
	if err != nil {
		serverError(w, err)
		return
	}
	id, err := s.store.AddToken(r.Context(), req.Name, hash, ttl)
	if err != nil {
		writeJSON(w, http.StatusConflict, Reply{Error: err.Error()})
		return
	}
	if err := s.store.Audit(r.Context(), req.Name, "token.create", strconv.FormatInt(id, 10)); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "id": id, "expires": time.Now().Add(ttl).UTC()})
}

func (s *Server) apiExec(w http.ResponseWriter, r *http.Request, conn string) {
	var req struct {
		Args  []string `json:"args"`
		Stdin *string  `json:"stdin"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	res, err := s.app.ExecArgs(r.Context(), req.Args, req.Stdin, conn)
	reply(w, res, err)
}

func (s *Server) apiWrite(w http.ResponseWriter, r *http.Request, conn string) {
	var req writeArgs
	if !readJSON(w, r, &req) {
		return
	}
	if req.Content == nil {
		reply(w, commands.Result{}, errNoContent)
		return
	}
	out, err := s.app.Write(r.Context(), req.Path, *req.Content, req.Version, conn)
	reply(w, commands.Result{Output: out}, err)
}

func (s *Server) apiEdit(w http.ResponseWriter, r *http.Request, conn string) {
	var req editArgs
	if !readJSON(w, r, &req) {
		return
	}
	if req.New == nil {
		reply(w, commands.Result{}, errNoNew)
		return
	}
	out, err := s.app.Edit(r.Context(), req.Path, req.Old, *req.New, req.All, req.Version, conn)
	reply(w, commands.Result{Output: out}, err)
}

// apiSecret returns one raw value, for "persona run".
func (s *Server) apiSecret(w http.ResponseWriter, r *http.Request, conn string) {
	var req struct {
		Ref string `json:"ref"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	name, err := vault.Parse(req.Ref)
	var value string
	if err == nil {
		value, err = s.app.Vault.Get(r.Context(), name, conn)
	}
	reply(w, commands.Result{Output: value}, err)
}

func (s *Server) apiExport(w http.ResponseWriter, r *http.Request, conn string) {
	data, err := s.app.Export(r.Context(), conn)
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="persona.zip"`)
	w.Write(data)
}

// TokenInfo describes a connection without its secret.
type TokenInfo struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	Created  time.Time `json:"created"`
	Expires  time.Time `json:"expires"`
	LastUsed time.Time `json:"last_used"`
	Current  bool      `json:"current"`
	App      bool      `json:"app,omitempty"` // signed in through OAuth
}

func (s *Server) apiTokens(w http.ResponseWriter, r *http.Request, current int64) {
	tokens, err := s.store.Tokens(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	out := []TokenInfo{}
	for _, t := range tokens {
		out = append(out, TokenInfo{t.ID, t.Name, t.Created, t.Expires, t.LastUsed, t.ID == current, t.App})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) apiRevoke(w http.ResponseWriter, r *http.Request, conn, raw string) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, Reply{Error: "bad token id"})
		return
	}
	s.revoke(w, r, conn, id)
}

func (s *Server) apiLogout(w http.ResponseWriter, r *http.Request, conn string, id int64) {
	s.revoke(w, r, conn, id)
}

func (s *Server) revoke(w http.ResponseWriter, r *http.Request, conn string, id int64) {
	found, err := s.store.RevokeToken(r.Context(), id)
	if err == nil && found {
		err = s.store.Audit(r.Context(), conn, "token.revoke", strconv.FormatInt(id, 10))
	}
	switch {
	case err != nil:
		serverError(w, err)
	case !found:
		writeJSON(w, http.StatusNotFound, Reply{Error: "no such connection"})
	default:
		writeJSON(w, http.StatusOK, Reply{Output: "revoked"})
	}
}
