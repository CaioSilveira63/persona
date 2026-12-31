package server

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Registration is open to anyone, as clients expect, so nothing is stored: the
// client ID carries the registration itself. It grants nothing; what protects
// the user is the sign-in screen, which shows where access is being sent.

const (
	clientPrefix = "p1."
	maxClientID  = 2048
	maxRedirects = 20
)

type oauthClient struct {
	Name      string   `json:"n,omitempty"`
	Redirects []string `json:"r"`
}

var errClient = errors.New("unknown app; remove it and add it again")

func decodeClient(id string) (oauthClient, error) {
	var c oauthClient
	encoded, ok := strings.CutPrefix(id, clientPrefix)
	if !ok || len(id) > maxClientID {
		return c, errClient
	}
	data, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || json.Unmarshal(data, &c) != nil {
		return c, errClient
	}
	return c, nil
}

func loopback(u *url.URL) bool {
	h := u.Hostname()
	return u.Scheme == "http" && (h == "localhost" || h == "127.0.0.1" || h == "::1")
}

// validRedirect allows HTTPS, and plain HTTP to this same machine.
func validRedirect(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.User == nil && u.Fragment == "" && u.Host != "" &&
		(u.Scheme == "https" || loopback(u))
}

// allows requires an exact match, except for the port of a local app, which it
// picks each time it runs.
func (c oauthClient) allows(redirect string) bool {
	asked, err := url.Parse(redirect)
	if err != nil || !validRedirect(redirect) {
		return false
	}
	for _, raw := range c.Redirects {
		if raw == redirect {
			return true
		}
		u, err := url.Parse(raw)
		if err == nil && loopback(u) && loopback(asked) && u.Hostname() == asked.Hostname() &&
			u.EscapedPath() == asked.EscapedPath() && u.RawQuery == asked.RawQuery {
			return true
		}
	}
	return false
}

// oauthRegister is dynamic client registration (RFC 7591) for public clients.
func (s *Server) oauthRegister(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string   `json:"client_name"`
		Redirects []string `json:"redirect_uris"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		oauthError(w, "invalid_client_metadata", "expected JSON")
		return
	}
	// Some apps send one list for all their environments. The ones not allowed are
	// left out, and the answer lists what was registered (RFC 7591, 3.2.1).
	asked := len(req.Redirects)
	req.Redirects = slices.DeleteFunc(req.Redirects, func(u string) bool { return !validRedirect(u) })
	if kept := len(req.Redirects); kept != asked || kept == 0 || kept > maxRedirects {
		log.Printf("oauth register: %d redirect URIs, %d allowed", asked, kept)
	}
	if len(req.Redirects) == 0 {
		oauthError(w, "invalid_redirect_uri", "give a redirect URI that uses https, or http on localhost")
		return
	}
	if len(req.Redirects) > maxRedirects {
		oauthError(w, "invalid_redirect_uri", "too many redirect URIs")
		return
	}
	if name := []rune(req.Name); len(name) > 80 {
		req.Name = string(name[:80])
	}
	data, err := json.Marshal(oauthClient{req.Name, req.Redirects})
	if err != nil {
		serverError(w, err)
		return
	}
	id := clientPrefix + base64.RawURLEncoding.EncodeToString(data)
	if len(id) > maxClientID {
		oauthError(w, "invalid_client_metadata", "registration too large")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"client_id": id, "client_id_issued_at": time.Now().Unix(), "client_name": req.Name,
		"redirect_uris": req.Redirects, "token_endpoint_auth_method": "none",
		"grant_types": []string{"authorization_code", "refresh_token"}, "response_types": []string{"code"},
	})
}
