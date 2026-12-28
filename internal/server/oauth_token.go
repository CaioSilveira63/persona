package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strconv"
	"time"

	"github.com/CaioSilveira63/persona/internal/auth"
	"github.com/CaioSilveira63/persona/internal/store"
)

const accessLife = time.Hour

// grantLife: a connection unused for as long as a CLI login lasts ends.
var grantLife = store.Lifetimes{Access: accessLife, Idle: DefaultTTL}

func (s *Server) oauthToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		oauthError(w, "invalid_request", "expected a form")
		return
	}
	form := r.PostForm
	if !s.resourceOK(form.Get("resource")) {
		oauthError(w, "invalid_target", "unknown resource")
		return
	}
	access, accessHash, err := auth.NewToken()
	if err != nil {
		serverError(w, err)
		return
	}
	refresh, refreshHash, err := auth.NewToken()
	if err != nil {
		serverError(w, err)
		return
	}
	client := form.Get("client_id")
	switch form.Get("grant_type") {
	case "authorization_code":
		code, ok := s.codes.take(auth.HashToken(form.Get("code")))
		sum := sha256.Sum256([]byte(form.Get("code_verifier")))
		challenge := base64.RawURLEncoding.EncodeToString(sum[:])
		_, password, _, err := s.store.User(r.Context())
		if err != nil {
			serverError(w, err)
			return
		}
		if !ok || code.client != client || code.redirect != form.Get("redirect_uri") || code.password != password ||
			subtle.ConstantTimeCompare([]byte(code.challenge), []byte(challenge)) != 1 {
			oauthError(w, "invalid_grant", "the code is wrong or expired; sign in again")
			return
		}
		id, err := s.store.AddGrant(r.Context(), code.name, client, accessHash, refreshHash, grantLife)
		if err != nil {
			oauthError(w, "invalid_grant", err.Error())
			return
		}
		if err := s.store.Audit(r.Context(), code.name, "token.create", strconv.FormatInt(id, 10)); err != nil {
			serverError(w, err)
			return
		}
	case "refresh_token":
		ok, err := s.store.RefreshGrant(r.Context(), client, auth.HashToken(form.Get("refresh_token")),
			accessHash, refreshHash, grantLife)
		if err != nil {
			serverError(w, err)
			return
		}
		if !ok {
			oauthError(w, "invalid_grant", "sign in again")
			return
		}
	default:
		oauthError(w, "unsupported_grant_type", "use authorization_code or refresh_token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"access_token": access, "refresh_token": refresh,
		"token_type": "Bearer", "expires_in": int(accessLife / time.Second)})
}
