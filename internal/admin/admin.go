// Package admin holds the commands run on the server itself, directly against
// the database.
package admin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/CaioSilveira63/persona/internal/auth"
	"github.com/CaioSilveira63/persona/internal/backup"
	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/server"
	"github.com/CaioSilveira63/persona/internal/store"
	"golang.org/x/term"
)

const usage = `persona admin set-user <name>   password from a prompt or stdin; ends all connections
persona admin token list | revoke <id|all> | create <name> [days]
persona admin restore <file> [notes,files,vault]
                                 put a backup back; asks for its password`

func readPassword(prompts ...string) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		b, err := io.ReadAll(io.LimitReader(os.Stdin, 4096))
		return strings.TrimRight(string(b), "\r\n"), err
	}
	typed := make([]string, len(prompts))
	for i, prompt := range prompts {
		fmt.Fprint(os.Stderr, prompt)
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		typed[i] = string(b)
	}
	if typed[0] != typed[len(typed)-1] {
		return "", errors.New("passwords differ")
	}
	return typed[0], nil
}

// Run executes one admin command. Work files go in the folder work.
func Run(app *commands.App, work string, args []string) error {
	ctx, db := context.Background(), app.Store
	switch {
	case len(args) == 2 && args[0] == "set-user":
		password, err := readPassword("New password: ", "Repeat: ")
		if err != nil {
			return err
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			return err
		}
		key, err := backup.NewKey(password)
		if err != nil {
			return err
		}
		if err := db.SetUser(ctx, args[1], hash, key); err != nil {
			return err
		}
		if _, err := db.RevokeToken(ctx, 0); err != nil {
			return err
		}
		fmt.Println("user set; all connections revoked")
		return db.Audit(ctx, "server", "user.set", args[1])
	case len(args) >= 2 && args[0] == "token":
		return token(ctx, db, args[1:])
	case (len(args) == 2 || len(args) == 3) && args[0] == "restore":
		return restore(ctx, app, work, args[1:])
	}
	return errors.New(usage)
}

func token(ctx context.Context, db *store.Store, args []string) error {
	switch {
	case args[0] == "list" && len(args) == 1:
		list, err := db.Tokens(ctx)
		if err != nil {
			return err
		}
		for _, t := range list {
			fmt.Printf("%d  %s  expires %s\n", t.ID, t.Name, t.Expires.Format("2006-01-02"))
		}
		return nil
	case args[0] == "revoke" && len(args) == 2:
		var id int64
		if args[1] != "all" {
			var err error
			if id, err = strconv.ParseInt(args[1], 10, 64); err != nil || id < 1 {
				return errors.New(usage)
			}
		}
		found, err := db.RevokeToken(ctx, id)
		if err == nil && !found && id != 0 {
			err = errors.New("no such connection")
		}
		if err != nil {
			return err
		}
		return db.Audit(ctx, "server", "token.revoke", args[1])
	case args[0] == "create" && (len(args) == 2 || len(args) == 3):
		ttl := server.DefaultTTL
		if len(args) == 3 {
			days, err := strconv.Atoi(args[2])
			if err != nil {
				return errors.New(usage)
			}
			ttl = time.Duration(days) * 24 * time.Hour
		}
		if err := server.ValidTokenRequest(args[1], ttl); err != nil {
			return err
		}
		value, hash, err := auth.NewToken()
		if err != nil {
			return err
		}
		if _, err := db.AddToken(ctx, args[1], hash, ttl); err != nil {
			return err
		}
		fmt.Println(value)
		return db.Audit(ctx, "server", "token.create", args[1])
	}
	return errors.New(usage)
}

func restore(ctx context.Context, app *commands.App, work string, args []string) error {
	locked, err := backup.NeedsPassword(args[0])
	if err != nil {
		return err
	}
	password := ""
	if locked {
		if password, err = readPassword("Password of the account when the backup was made: "); err != nil {
			return err
		}
	}
	m, err := backup.Inspect(args[0], password)
	if err != nil {
		return err
	}
	parts := m.Parts
	if len(args) == 2 {
		if parts, err = store.ParseParts(args[1]); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(work, 0o700); err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err := backup.Restore(ctx, app, work, args[0], password, parts, "server"); err != nil {
		return err
	}
	fmt.Println("restored; the server does not need a restart")
	return nil
}
