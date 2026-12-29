package server

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/CaioSilveira63/persona/internal/backup"
)

// What Settings downloads is what it takes back; anything else is refused.
func TestWebBackup(t *testing.T) {
	s, h := start(t)
	file := filepath.Join(t.TempDir(), "p.db")
	s.cfg.Backups = backup.New(file, filepath.Dir(file))
	restarted := 0
	s.cfg.Restart = func() { restarted++ }
	web := browser(t, h.URL)
	if code, reply := web("POST", "login", `{"username":"alice","password":"`+password+`"}`); code != 200 {
		t.Fatal(code, reply)
	}
	code, copied := web("GET", "backup", "")
	if code != 200 || !strings.HasPrefix(copied, "SQLite format 3") {
		t.Fatal(code, len(copied))
	}
	if code, _ := web("POST", "backup/restore", "holiday photo"); code != 422 || restarted != 0 {
		t.Fatal(code, restarted)
	}
	if code, reply := web("POST", "backup/restore", copied); code != 200 || restarted != 1 {
		t.Fatal(code, reply, restarted)
	}
	if left, _ := filepath.Glob(file + "*"); len(left) != 1 {
		t.Fatal(left)
	}
}
