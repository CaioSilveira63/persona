// Package commands implements the virtual terminal shared by MCP and the CLI.
package commands

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"

	"github.com/CaioSilveira63/persona/internal/bucket"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vault"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

// App holds what every command needs.
type App struct {
	Store   *store.Store
	Vault   *vault.Vault
	Bucket  bucket.Bucket
	BaseURL string
	bytes   sync.RWMutex // held to read or add stored bytes, taken whole to clean them up
}

// session is the state of one call.
type session struct {
	*App
	ctx   context.Context
	conn  string
	notes []string
	noted map[string]bool
	image *Image
}

func (s *session) tx(fn func(*sql.Tx) error) error { return s.Store.Tx(s.ctx, fn) }

func (s *session) note(key, text string) {
	if !s.noted[key] {
		s.noted[key] = true
		s.notes = append(s.notes, text)
	}
}

func (s *session) noteRev(path string, rev int64) {
	s.note("v:"+path, fmt.Sprintf("[%s v%d]", vpath.Show(path), rev))
}

const maxIndex = 8000

// noteIndex attaches the folder's rule book when an agent navigates into it.
func (s *session) noteIndex(tx *sql.Tx, dir string) {
	p := vpath.Join(dir, "index.md")
	n, err := s.Store.Get(s.ctx, tx, p)
	if err != nil || n.Dir {
		return
	}
	body := strings.TrimRight(n.Content, "\n")
	if len(body) > maxIndex {
		body = strings.ToValidUTF8(body[:maxIndex], "") + "\n… (cat " + vpath.Show(p) + " for the rest)"
	}
	s.note("i:"+p, fmt.Sprintf("--- %s v%d (folder rules) ---\n%s", vpath.Show(p), n.Rev, body))
}

// cleanArg normalizes a path argument.
func cleanArg(p string) (string, error) { return vpath.Clean(p) }
