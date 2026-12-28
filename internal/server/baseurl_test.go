package server

import "testing"

func TestNormalURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://Persona.Example.com/":    "https://persona.example.com",
		"https://persona.example.com:443": "https://persona.example.com",
		"http://localhost:80":             "http://localhost",
		"http://localhost:8080":           "http://localhost:8080",
	} {
		if got := normalURL(in); got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}
