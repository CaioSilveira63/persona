package server

import (
	"log"
	"net/http"
)

// Persona is its own OAuth authorization server, which is how chat apps add a
// remote MCP server: they register, send the user to a screen where the single
// account signs in and names the connection, and receive tokens for it.

const resourceMetadata = "/.well-known/oauth-protected-resource"

// oauthRoute serves the OAuth endpoints and reports whether the request was one.
func (s *Server) oauthRoute(w http.ResponseWriter, r *http.Request) bool {
	get := r.Method == http.MethodGet || r.Method == http.MethodHead
	post := r.Method == http.MethodPost
	switch path := r.URL.Path; {
	case get && (path == resourceMetadata || path == resourceMetadata+"/mcp"):
		writeJSON(w, http.StatusOK, map[string]any{
			"resource":                 s.cfg.BaseURL + "/mcp",
			"authorization_servers":    []string{s.cfg.BaseURL},
			"bearer_methods_supported": []string{"header"},
		})
	case get && path == "/.well-known/oauth-authorization-server":
		writeJSON(w, http.StatusOK, map[string]any{
			"issuer":                                         s.cfg.BaseURL,
			"authorization_endpoint":                         s.cfg.BaseURL + "/oauth/authorize",
			"token_endpoint":                                 s.cfg.BaseURL + "/oauth/token",
			"registration_endpoint":                          s.cfg.BaseURL + "/oauth/register",
			"response_types_supported":                       []string{"code"},
			"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
			"code_challenge_methods_supported":               []string{"S256"},
			"token_endpoint_auth_methods_supported":          []string{"none"},
			"authorization_response_iss_parameter_supported": true,
		})
	case post && path == "/oauth/register":
		s.withSmallBody(w, r, s.oauth, s.oauthRegister)
	case post && path == "/oauth/token":
		s.withSmallBody(w, r, s.oauth, s.oauthToken)
	case post && path == "/oauth/approve":
		s.withLoginBody(w, r, s.oauthApprove)
	default:
		return false
	}
	return true
}

func oauthError(w http.ResponseWriter, code, description string) {
	// Logs the code only, never the client text, like every other log line.
	log.Printf("oauth error %s", code)
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": code, "error_description": description})
}
