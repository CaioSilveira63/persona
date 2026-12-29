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
	"strconv"
	"strings"
	"syscall"
	"time"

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

func openStore() (*store.Store, error) {
	privateFiles()
	return store.Open(env("PERSONA_DB", "/data/persona.db"))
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

func serve() error {
	key, err := vaultKey()
	if err != nil {
		return err
	}
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	v, err := vault.New(db, key)
	if err != nil {
		return err
	}
	requireProxy, err := strconv.ParseBool(env("PERSONA_REQUIRE_PROXY", "false"))
	if err != nil {
		return errors.New("PERSONA_REQUIRE_PROXY must be true or false")
	}
	cfg := server.Config{
		BaseURL:      env("PERSONA_BASE_URL", "http://localhost:8080"),
		RequireProxy: requireProxy,
	}
	if p := os.Getenv("PERSONA_PROXY_IP"); p != "" {
		if cfg.Proxy, err = netip.ParseAddr(p); err != nil {
			return errors.New("PERSONA_PROXY_IP is not an IP address")
		}
	}
	if _, _, ok, err := db.User(context.Background()); err != nil {
		return err
	} else if !ok {
		if cfg.SetupCode = os.Getenv("PERSONA_SETUP_CODE"); cfg.SetupCode == "" {
			cfg.SetupCode = rand.Text()
			log.Printf("no user yet: open %s/setup#%s to create it", strings.TrimRight(cfg.BaseURL, "/"), cfg.SetupCode)
		} else if len(cfg.SetupCode) < minSetupCode {
			return fmt.Errorf("PERSONA_SETUP_CODE must have at least %d characters", minSetupCode)
		}
	}
	srv := server.New(&commands.App{Store: db, Vault: v}, cfg).HTTPServer(env("PERSONA_LISTEN", defaultListen))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
		return err
	}
	// ListenAndServe returns as soon as shutdown starts, not when it ends.
	<-drained
	return nil
}
