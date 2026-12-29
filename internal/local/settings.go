// Package local installs Persona on the user's own computer: one folder with
// the data, and a service that starts at login.
package local

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	settingsFile = "persona.env"
	keyFile      = "vault.key"
	dbFile       = "persona.db"
)

// Dir is the folder that holds everything an installed Persona owns.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "persona"), nil
	case "windows":
		dir, err := os.UserCacheDir() // %LocalAppData%
		return filepath.Join(dir, "persona"), err
	}
	if data := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(data) {
		return filepath.Join(data, "persona"), nil
	}
	return filepath.Join(home, ".local", "share", "persona"), nil
}

// Load puts the settings of dir in the environment, which the server reads.
// Variables already set win.
func Load(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, settingsFile))
	if err != nil {
		return err
	}
	set := map[string]string{
		"PERSONA_DB":             filepath.Join(dir, dbFile),
		"PERSONA_VAULT_KEY_FILE": filepath.Join(dir, keyFile),
	}
	lines := bufio.NewScanner(bytes.NewReader(data))
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("%s: each line must be NAME=value", filepath.Join(dir, settingsFile))
		}
		set[strings.TrimSpace(name)] = strings.TrimSpace(value)
	}
	for name, value := range set {
		if _, ok := os.LookupEnv(name); !ok {
			os.Setenv(name, value)
		}
	}
	return lines.Err()
}

// prepare creates the folder, the vault key and the settings that are missing.
// It never replaces what is there.
func prepare(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	key := filepath.Join(dir, keyFile)
	if !exists(key) {
		if exists(filepath.Join(dir, dbFile)) {
			return errors.New(key + " is missing, and the vault cannot be read without it; put it back from your backup")
		}
		if err := create(key, base64.StdEncoding.EncodeToString(random(32))+"\n"); err != nil {
			return err
		}
	}
	settings := filepath.Join(dir, settingsFile)
	if exists(settings) {
		return nil
	}
	port, err := freePort()
	if err != nil {
		return err
	}
	return create(settings, fmt.Sprintf(`# Settings of Persona. Run "persona install" after a change.
PERSONA_LISTEN=127.0.0.1:%d
PERSONA_BASE_URL=http://localhost:%d
TZ=%s
# Creates your user on the first visit. It has no use after that.
PERSONA_SETUP_CODE=%s
`, port, port, timeZone(), base64.RawURLEncoding.EncodeToString(random(24))))
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, os.ErrNotExist)
}

// create writes a new private file, whole or not at all.
func create(path, content string) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func random(n int) []byte {
	b := make([]byte, n)
	rand.Read(b) // never fails
	return b
}

// timeZone is the name of this computer's time zone, or UTC when unknown.
func timeZone() string {
	if target, err := filepath.EvalSymlinks("/etc/localtime"); err == nil {
		// macOS keeps its zones in a folder such as zoneinfo.default.
		if _, after, ok := strings.Cut(target, "/zoneinfo"); ok {
			if _, name, ok := strings.Cut(after, "/"); ok {
				return name
			}
		}
	}
	if name, err := os.ReadFile("/etc/timezone"); err == nil && len(bytes.TrimSpace(name)) > 0 {
		return string(bytes.TrimSpace(name))
	}
	return "UTC"
}
