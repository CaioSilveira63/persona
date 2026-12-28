package cli

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/term"
)

var notInName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// defaultName names a connection after this computer, within the limits the
// server sets for names.
func defaultName(host string) string {
	name := "cli@" + notInName.ReplaceAllString(host, "-")
	return name[:min(len(name), 40)]
}

func login(args []string) error {
	host, _ := os.Hostname()
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	name := fs.String("name", defaultName(host), "name of this connection")
	days := fs.Int("days", 90, "days until the login expires")
	user := fs.String("username", "", "username (asked if empty)")
	file := fs.String("password-file", "", "read the password from a file")
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		args = append(args[1:], args[0])
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: persona login <url> [--username u] [--password-file f] [--name n] [--days n]")
	}
	c := config{URL: strings.TrimRight(fs.Arg(0), "/")}
	if err := checkURL(c.URL); err != nil {
		return err
	}
	username := *user
	if username == "" {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return errors.New("pass --username when there is no terminal")
		}
		fmt.Fprint(os.Stderr, "Username: ")
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return err
		}
		username = strings.TrimSpace(line)
	}
	var password string
	if *file != "" {
		data, err := os.ReadFile(*file)
		if err != nil {
			return err
		}
		password = strings.TrimRight(string(data), "\r\n")
	} else {
		var err error
		if password, err = readSecret("Password: "); err != nil {
			return err
		}
	}
	var res struct {
		Token   string    `json:"token"`
		ID      int64     `json:"id"`
		Expires time.Time `json:"expires"`
	}
	err := c.request(http.MethodPost, "/api/login", map[string]any{
		"username": username, "password": password, "name": *name, "ttl_seconds": *days * 86400}, &res)
	if err != nil {
		return err
	}
	c.Token, c.TokenID = res.Token, res.ID
	if err := saveConfig(c); err != nil {
		return err
	}
	fmt.Printf("logged in to %s as connection %d (%s), expires %s\n", c.URL, res.ID, *name, res.Expires.Format("2006-01-02"))
	return nil
}

func logout(c config) error {
	err := c.request(http.MethodPost, "/api/logout", nil, nil)
	path, perr := configPath()
	if perr == nil {
		os.Remove(path)
	}
	if err != nil {
		return fmt.Errorf("local login removed, but the server did not confirm: %w", err)
	}
	fmt.Println("logged out")
	return nil
}
