package server

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/CaioSilveira63/persona/internal/vault"
)

type webSecret struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Updated     time.Time `json:"updated"`
}

type secretArgs struct {
	Name string `json:"name"`
}

func (a secretArgs) ref() string { return vault.Prefix + a.Name }

func (s *Server) webVault(w http.ResponseWriter, r *http.Request, _ int64) {
	out := []webSecret{}
	err := s.read(r.Context(), func(tx *sql.Tx) error {
		entries, err := s.store.Secrets(r.Context(), tx)
		for _, e := range entries {
			out = append(out, webSecret{e.Name, e.Description, e.Updated})
		}
		return err
	})
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) webVaultSet(w http.ResponseWriter, r *http.Request, _ int64) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Value       string `json:"value"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	args := []string{"vault", "set", secretArgs{req.Name}.ref(), "-d", req.Description}
	// The value travels as standard input, which messages never echo.
	res, err := s.app.ExecArgs(r.Context(), args, &req.Value, webConn)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, Reply{Output: res.Output})
}

func (s *Server) webVaultReveal(w http.ResponseWriter, r *http.Request, _ int64) {
	var req secretArgs
	if !readJSON(w, r, &req) {
		return
	}
	name, err := vault.Parse(req.ref())
	var value string
	if err == nil {
		value, err = s.app.Vault.Get(r.Context(), name, webConn)
	}
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"value": value})
}

func (s *Server) webVaultDelete(w http.ResponseWriter, r *http.Request, _ int64) {
	var req secretArgs
	if readJSON(w, r, &req) {
		s.command(w, r, "vault", "rm", req.ref())
	}
}
