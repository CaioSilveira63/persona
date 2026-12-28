package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthcheck(t *testing.T) {
	status := http.StatusOK
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Error(r.URL.Path)
		}
		w.WriteHeader(status)
	}))
	addr := strings.TrimPrefix(h.URL, "http://")
	_, port, _ := strings.Cut(addr, ":")
	for _, listen := range []string{addr, ":" + port, "0.0.0.0:" + port} {
		if err := healthcheck(listen); err != nil {
			t.Error(listen, err)
		}
	}
	status = http.StatusServiceUnavailable
	if healthcheck(addr) == nil {
		t.Error("a failing server is healthy")
	}
	h.Close()
	if healthcheck(addr) == nil {
		t.Error("a stopped server is healthy")
	}
}
