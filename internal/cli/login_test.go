package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/CaioSilveira63/persona/internal/server"
)

func TestDefaultNameIsAccepted(t *testing.T) {
	for _, host := range []string{"", "laptop.local", "José's Mac", strings.Repeat("long-host.", 9)} {
		if err := server.ValidTokenRequest(defaultName(host), time.Hour); err != nil {
			t.Errorf("%q: %v", host, err)
		}
	}
}
