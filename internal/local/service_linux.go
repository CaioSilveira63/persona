package local

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const unitName = "persona.service"

func unitPath() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "systemd", "user", unitName), err
}

// unitQuote writes one argument of ExecStart.
func unitQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`, `$`, `$$`).Replace(s) + `"`
}

func unit(program, dir string) string {
	return fmt.Sprintf(`[Unit]
Description=Persona

[Service]
ExecStart=%s serve %s
Restart=on-failure
NoNewPrivileges=yes

[Install]
WantedBy=default.target
`, unitQuote(program), unitQuote(dir))
}

func startService(program, dir string) error {
	path, err := unitPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(unit(program, dir)), 0o644); err != nil {
		return err
	}
	for _, args := range [][]string{{"daemon-reload"}, {"enable", unitName}, {"restart", unitName}} {
		if err := run("systemctl", append([]string{"--user"}, args...)...); err != nil {
			return err
		}
	}
	return nil
}

func stopService() error {
	path, err := unitPath()
	if err != nil || !exists(path) {
		return err
	}
	if err := run("systemctl", "--user", "disable", "--now", unitName); err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	return run("systemctl", "--user", "daemon-reload")
}

func logHint(string) string { return "journalctl --user -u persona" }
