package local

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func clearEnv(t *testing.T) {
	for _, name := range []string{"PERSONA_DB", "PERSONA_VAULT_KEY_FILE", "PERSONA_LISTEN", "PERSONA_BASE_URL", "PERSONA_SETUP_CODE", "TZ"} {
		t.Setenv(name, "") // restores it after the test
		os.Unsetenv(name)
	}
}

func TestPrepareAndLoad(t *testing.T) {
	clearEnv(t)
	dir := filepath.Join(t.TempDir(), "my persona")
	if err := prepare(dir); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	key, settings := read(keyFile), read(settingsFile)
	if b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(key)); err != nil || len(b) != 32 {
		t.Fatal("vault key", err, len(b))
	}
	// Installing again must not touch the key, the address or the code.
	if err := prepare(dir); err != nil {
		t.Fatal(err)
	}
	if read(keyFile) != key || read(settingsFile) != settings {
		t.Fatal("a second install replaced the settings")
	}

	t.Setenv("TZ", "Europe/Lisbon")
	if err := Load(dir); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(os.Getenv("PERSONA_LISTEN"), "127.0.0.1:") {
		t.Fatal("must listen on this computer only:", os.Getenv("PERSONA_LISTEN"))
	}
	if len(os.Getenv("PERSONA_SETUP_CODE")) < 32 || os.Getenv("PERSONA_DB") != filepath.Join(dir, dbFile) {
		t.Fatal(os.Getenv("PERSONA_DB"))
	}
	if os.Getenv("TZ") != "Europe/Lisbon" {
		t.Fatal("the file replaced a variable that was set")
	}
}

func TestPrepareKeepsALostKeyVisible(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, dbFile), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := prepare(dir); err == nil || !strings.Contains(err.Error(), keyFile) {
		t.Fatal("made a new key for an existing vault:", err)
	}
}
