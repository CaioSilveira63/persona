package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/CaioSilveira63/persona/internal/backup"
	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/server"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vault"
)

const (
	defaultListen = ":8080"
	minSetupCode  = 16
)

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func dbFile() string { return env("PERSONA_DB", "/data/persona.db") }

func openBackups() *backup.Backups {
	return backup.New(dbFile(), env("PERSONA_BACKUP_DIR", filepath.Join(filepath.Dir(dbFile()), "backups")))
}

// openStore backs the database up before upgrading it.
func openStore(backups *backup.Backups) (*store.Store, error) {
	return store.OpenWith(dbFile(), func(db *store.Store) error {
		_, err := backups.Create(context.Background(), db, backup.BeforeUpgrade)
		return err
	})
}

// vaultKey comes from outside the database: a variable or a file.
func vaultKey() (string, error) {
	if file := os.Getenv("PERSONA_VAULT_KEY_FILE"); file != "" {
		b, err := os.ReadFile(file)
		return string(b), err
	}
	key := os.Getenv("PERSONA_VAULT_KEY")
	os.Unsetenv("PERSONA_VAULT_KEY")
	if key == "" {
		return "", errors.New("set PERSONA_VAULT_KEY or PERSONA_VAULT_KEY_FILE (openssl rand -base64 32)")
	}
	return key, nil
}

// serve runs the server, starting it over when a backup is to be restored.
func serve() error {
	privateFiles()
	key, err := vaultKey()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	for restart := true; restart && err == nil; {
		restart, err = serveOnce(ctx, key)
	}
	return err
}

func serveOnce(ctx context.Context, key string) (restart bool, err error) {
	backups := openBackups()
	if err := backups.Apply(ctx); err != nil {
		return false, err
	}
	db, err := openStore(backups)
	if err != nil {
		return false, err
	}
	defer db.Close()
	v, err := vault.New(db, key)
	if err != nil {
		return false, err
	}
	requireProxy, err := strconv.ParseBool(env("PERSONA_REQUIRE_PROXY", "false"))
	if err != nil {
		return false, errors.New("PERSONA_REQUIRE_PROXY must be true or false")
	}
	if n, err := v.Unreadable(ctx); err != nil {
		return false, err
	} else if n > 0 {
		log.Printf("%d vault entries were saved with another key and cannot be read", n)
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	var restore atomic.Bool
	cfg := server.Config{
		BaseURL:      env("PERSONA_BASE_URL", "http://localhost:8080"),
		RequireProxy: requireProxy,
		Backups:      backups,
		Restart:      func() { restore.Store(true); stop() },
	}
	if p := os.Getenv("PERSONA_PROXY_IP"); p != "" {
		if cfg.Proxy, err = netip.ParseAddr(p); err != nil {
			return false, errors.New("PERSONA_PROXY_IP is not an IP address")
		}
	}
	if _, _, ok, err := db.User(context.Background()); err != nil {
		return false, err
	} else if !ok {
		if cfg.SetupCode = os.Getenv("PERSONA_SETUP_CODE"); cfg.SetupCode == "" {
			cfg.SetupCode = rand.Text()
			log.Printf("no user yet: open %s/setup#%s to create it", strings.TrimRight(cfg.BaseURL, "/"), cfg.SetupCode)
		} else if len(cfg.SetupCode) < minSetupCode {
			return false, fmt.Errorf("PERSONA_SETUP_CODE must have at least %d characters", minSetupCode)
		}
	}
	srv := server.New(&commands.App{Store: db, Vault: v}, cfg).HTTPServer(env("PERSONA_LISTEN", defaultListen))

	idle := make(chan struct{})
	go func() {
		defer close(idle)
		backups.Run(ctx, db)
	}()
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Printf("persona %s listening on %s", server.Version, srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		stop()
		<-idle
		return false, err
	}
	// ListenAndServe returns as soon as shutdown starts, not when it ends.
	<-drained
	<-idle
	return restore.Load(), nil
}
