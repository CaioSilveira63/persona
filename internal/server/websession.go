package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/CaioSilveira63/persona/internal/auth"
	"github.com/CaioSilveira63/persona/internal/store"
)

// webHeader must be present on every web API call. Another site cannot add it
// without a CORS preflight, which is never granted.
const webHeader = "X-Persona-Web"

func (s *Server) secure() bool { return strings.HasPrefix(s.cfg.BaseURL, "https://") }

func (s *Server) cookieName() string {
	if s.secure() {
		return "__Host-device"
	}
	return "device"
}

func (s *Server) setCookie(w http.ResponseWriter, value string, maxAge time.Duration) {
	age := int(maxAge / time.Second)
	if age <= 0 {
		age = -1 // delete
	}
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(), Value: value, Path: "/", HttpOnly: true,
		Secure: s.secure(), SameSite: http.SameSiteStrictMode, MaxAge: age})
}

func (s *Server) cookie(r *http.Request) string {
	c, err := r.Cookie(s.cookieName())
	if err != nil {
		return ""
	}
	return c.Value
}

func (s *Server) signIn(w http.ResponseWriter, r *http.Request) error {
	value, hash, err := auth.NewToken()
	if err != nil {
		return err
	}
	if err := s.store.AddDevice(r.Context(), deviceLabel(r.UserAgent()), hash); err != nil {
		return err
	}
	s.setCookie(w, value, store.DeviceIdle)
	return nil
}

// sameOrigin rejects requests sent from another site.
func (s *Server) sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	return o == "" || o == s.cfg.BaseURL
}

// deviceLabel names a browser from its user agent, using only fixed words.
func deviceLabel(agent string) string {
	pick := func(table [][2]string, fallback string) string {
		for _, t := range table {
			if strings.Contains(agent, t[0]) {
				return t[1]
			}
		}
		return fallback
	}
	browser := pick([][2]string{{"Edg", "Edge"}, {"OPR/", "Opera"}, {"SamsungBrowser", "Samsung Internet"},
		{"Firefox", "Firefox"}, {"FxiOS", "Firefox"}, {"CriOS", "Chrome"}, {"Chrome", "Chrome"}, {"Safari", "Safari"}}, "Browser")
	system := pick([][2]string{{"Android", "Android"}, {"iPhone", "iPhone"}, {"iPad", "iPad"}, {"Windows", "Windows"},
		{"Mac OS X", "Mac"}, {"CrOS", "ChromeOS"}, {"Linux", "Linux"}}, "unknown system")
	return browser + " on " + system
}
