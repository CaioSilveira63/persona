package server

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/CaioSilveira63/persona/internal/auth"
)

// resourceOK accepts the ways a client may name this server.
func (s *Server) resourceOK(resource string) bool {
	switch strings.TrimRight(resource, "/") {
	case "", s.cfg.BaseURL, s.cfg.BaseURL + "/mcp":
		return true
	}
	return false
}

// oauthApprove is the sign-in screen's submit. It takes the password every
// time, so no cookie is involved and another site cannot approve for the user.
func (s *Server) oauthApprove(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get(webHeader) == "" || !s.sameOrigin(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var req struct {
		ClientID  string `json:"client_id"`
		Redirect  string `json:"redirect_uri"`
		Type      string `json:"response_type"`
		Challenge string `json:"code_challenge"`
		Method    string `json:"code_challenge_method"`
		State     string `json:"state"`
		Resource  string `json:"resource"`
		Username  string `json:"username"`
		Password  string `json:"password"`
		Name      string `json:"name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	client, err := decodeClient(req.ClientID)
	if err != nil || !client.allows(req.Redirect) || req.Type != "code" || req.Method != "S256" ||
		len(req.Challenge) != 43 || !s.resourceOK(req.Resource) {
		writeJSON(w, http.StatusBadRequest, Reply{Error: "this sign-in link is not valid; start again from your app"})
		return
	}
	if !s.passwordOK(w, r, req.Username, req.Password) {
		return
	}
	if err := ValidTokenRequest(req.Name, accessLife); err != nil {
		fail(w, err)
		return
	}
	_, password, _, err := s.store.User(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	code, hash, err := auth.NewToken()
	if err != nil {
		serverError(w, err)
		return
	}
	s.codes.add(hash, authCode{client: req.ClientID, redirect: req.Redirect, challenge: req.Challenge,
		name: req.Name, password: password})
	to, err := url.Parse(req.Redirect)
	if err != nil {
		serverError(w, err)
		return
	}
	q := to.Query()
	q.Set("code", code)
	q.Set("iss", s.cfg.BaseURL)
	if req.State != "" {
		q.Set("state", req.State)
	}
	to.RawQuery = q.Encode()
	writeJSON(w, http.StatusOK, map[string]string{"redirect": to.String()})
}
