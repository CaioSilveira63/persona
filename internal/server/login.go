package server

import (
	"context"
	"crypto/subtle"
	"errors"

	"github.com/CaioSilveira63/persona/internal/auth"
)

var (
	errCredentials = errors.New("invalid username or password")
	errLocked      = errors.New("too many attempts; try again later")
)

// checkLogin verifies the single account under the attempt limit and returns
// the stored hash.
func (s *Server) checkLogin(ctx context.Context, ip, username, password string) (string, error) {
	if !s.limiter.Attempt(ip) {
		return "", errLocked
	}
	name, hash, ok, err := s.store.User(ctx)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errCredentials
	}
	// The hash is always checked, so a wrong username takes the same time.
	match, err := auth.VerifyPassword(hash, password)
	if err != nil {
		return "", err
	}
	if subtle.ConstantTimeCompare([]byte(name), []byte(username)) != 1 || !match {
		return "", errCredentials
	}
	s.limiter.Success(ip)
	return hash, nil
}
