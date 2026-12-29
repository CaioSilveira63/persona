package local

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const label = "dev.30doradus.persona"

func plistPath() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist"), err
}

func domain() string { return fmt.Sprintf("gui/%d", os.Getuid()) }

func logPath(dir string) string { return filepath.Join(dir, "persona.log") }

func plist(program, dir string) string {
	text := func(s string) string {
		var b strings.Builder
		xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>%s</string>
	<key>ProgramArguments</key>
	<array><string>%s</string><string>serve</string><string>%s</string></array>
	<key>RunAtLoad</key><true/>
	<key>KeepAlive</key><true/>
	<key>StandardErrorPath</key><string>%s</string>
</dict>
</plist>
`, label, text(program), text(dir), text(logPath(dir)))
}

func startService(program, dir string) error {
	path, err := plistPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(plist(program, dir)), 0o644); err != nil {
		return err
	}
	run("launchctl", "bootout", domain()+"/"+label) // fails when it was not running
	// The old one takes a moment to leave, and bootstrap fails until then.
	for range 20 {
		if err = run("launchctl", "bootstrap", domain(), path); err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return err
}

func stopService() error {
	path, err := plistPath()
	if err != nil || !exists(path) {
		return err
	}
	run("launchctl", "bootout", domain()+"/"+label) // fails when it was not running
	return os.Remove(path)
}

func logHint(dir string) string { return fmt.Sprintf("cat %q", logPath(dir)) }
