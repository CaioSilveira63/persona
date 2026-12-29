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
	"github.com/CaioSilveira63/persona/internal/server"
	"github.com/CaioSilveira63/persona/internal/store"
	"golang.org/x/term"
)

const usage = `persona admin set-user <name>   password from a prompt or stdin; ends all connections
persona admin token list | revoke <id|all> | create <name> [days]
persona admin backup             make a copy of the database now
persona admin backup list
persona admin restore <name>     put a copy back when the server restarts`

func readPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		b, err := io.ReadAll(io.LimitReader(os.Stdin, 4096))
		return strings.TrimRight(string(b), "\r\n"), err
	}
	var typed [2]string
	for i, prompt := range []string{"New password: ", "Repeat: "} {
		fmt.Fprint(os.Stderr, prompt)
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		typed[i] = string(b)
	}
	if typed[0] != typed[1] {
		return "", errors.New("passwords differ")
	}
	return typed[0], nil
}

// Run executes one admin command.
func Run(db *store.Store, backups *backup.Backups, args []string) error {
	ctx := context.Background()
	switch {
	case len(args) == 2 && args[0] == "set-user":
		password, err := readPassword()
		if err != nil {
			return err
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			return err
		}
		if err := db.SetUser(ctx, args[1], hash); err != nil {
			return err
		}
		if _, err := db.RevokeToken(ctx, 0); err != nil {
			return err
		}
		fmt.Println("user set; all connections revoked")
		return db.Audit(ctx, "server", "user.set", args[1])
	case len(args) >= 2 && args[0] == "token":
		return token(ctx, db, args[1:])
	case len(args) == 1 && args[0] == "backup":
		b, err := backups.Create(ctx, db, backup.Manual)
		if err == nil {
			fmt.Println(b.Name)
		}
		return err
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

// Restore runs the backup commands that must work even when the database does
// not open. done is false for any other command.
func Restore(backups *backup.Backups, args []string) (done bool, err error) {
	switch {
	case len(args) == 2 && args[0] == "backup" && args[1] == "list":
		all, err := backups.List()
		for _, b := range all {
			fmt.Printf("%s  %d KB\n", b.Name, (b.Size+1023)/1024)
		}
		return true, err
	case len(args) == 2 && args[0] == "restore":
		err := backups.Stage(context.Background(), args[1])
		if err == nil {
			fmt.Println("ready; restart the server to finish. The current database is backed up first.")
		}
		return true, err
	}
	return false, nil
}
