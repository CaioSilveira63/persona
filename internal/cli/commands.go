package cli

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/CaioSilveira63/persona/internal/server"
)

const usage = `persona install                             run Persona on this computer, or update it
persona uninstall                           stop running it; keeps the data
persona login <url> | logout
persona <command> [args]      the same commands as the MCP (persona help lists them)
persona write <path> [--version N] < file
persona edit <path> <old> <new> [--all] [--version N]
persona vault set <name> [-d <description>] value from a prompt or stdin
persona put <local file> <path> [--version N]   store any file, such as an image or PDF
persona get <path> [local file]
persona run --env NAME=vault:<name> ... -- program [args]
persona export [file.zip]                   notes and files, readable; no vault
persona backup [file] [--only notes,files,vault]
                                            everything, encrypted; opens with your password
persona token list | revoke <id>
persona mcp                                 MCP over stdio, using this login
persona version`

// Run executes one client invocation.
func Run(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Println("persona", server.Version)
		return nil
	}
	if args[0] == "login" {
		return login(args[1:])
	}
	c, err := loadConfig()
	if err != nil {
		return err
	}
	switch args[0] {
	case "logout":
		return logout(c)
	case "write":
		return write(c, args[1:])
	case "edit":
		return edit(c, args[1:])
	case "put":
		return put(c, args[1:])
	case "get":
		return get(c, args[1:])
	case "backup":
		return makeBackup(c, args[1:])
	case "run":
		return runEnv(c, args[1:])
	case "export":
		return export(c, args[1:])
	case "token":
		return tokens(c, args[1:])
	case "mcp":
		return bridge(c, os.Stdin, os.Stdout)
	}
	in := map[string]any{"args": args}
	// A value typed as an argument would stay in the shell history.
	if needsValue(args) {
		value, err := readValue()
		if err != nil {
			return err
		}
		in["stdin"] = value
	}
	return c.command("/api/exec", in, os.Stdout, os.Stderr)
}

// needsValue reports a "vault set" that names an entry but carries no value.
func needsValue(args []string) bool {
	if len(args) < 3 || args[0] != "vault" || args[1] != "set" {
		return false
	}
	return len(args) == 3 || len(args) == 5 && args[3] == "-d"
}

// takeOptions splits --version N and --all from the positional arguments.
func takeOptions(args []string) (rest []string, version int64, all bool, err error) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--":
			return append(rest, args[i+1:]...), version, all, nil
		case "--all":
			all = true
		case "--version":
			if i+1 == len(args) {
				return nil, 0, false, errors.New("--version needs a number")
			}
			i++
			if version, err = strconv.ParseInt(strings.TrimPrefix(args[i], "v"), 10, 64); err != nil {
				return nil, 0, false, errors.New("--version needs a number")
			}
		default:
			rest = append(rest, args[i])
		}
	}
	return rest, version, all, nil
}

func write(c config, args []string) error {
	rest, version, _, err := takeOptions(args)
	if err != nil {
		return err
	}
	if len(rest) != 1 {
		return errors.New("usage: persona write <path> [--version N] < file")
	}
	content, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
	if err != nil {
		return err
	}
	return c.command("/api/write", map[string]any{"path": rest[0], "content": string(content), "version": version}, os.Stdout, os.Stderr)
}

func edit(c config, args []string) error {
	rest, version, all, err := takeOptions(args)
	if err != nil {
		return err
	}
	if len(rest) != 3 {
		return errors.New("usage: persona edit <path> <old> <new> [--all] [--version N]")
	}
	return c.command("/api/edit", map[string]any{"path": rest[0], "old": rest[1], "new": rest[2], "all": all, "version": version}, os.Stdout, os.Stderr)
}

func export(c config, args []string) error {
	name := "persona-" + time.Now().Format("2006-01-02") + ".zip"
	if len(args) == 1 {
		name = args[0]
	} else if len(args) > 1 {
		return errors.New("usage: persona export [file.zip]")
	}
	return c.download("/api/export", name)
}

func tokens(c config, args []string) error {
	switch {
	case len(args) == 1 && args[0] == "list":
		var list []server.TokenInfo
		if err := c.request(http.MethodGet, "/api/tokens", nil, &list); err != nil {
			return err
		}
		for _, t := range list {
			used, current := "never", ""
			if !t.LastUsed.IsZero() {
				used = t.LastUsed.Format("2006-01-02 15:04Z")
			}
			if t.Current {
				current = "  (this one)"
			}
			fmt.Printf("%d  %s  expires %s  last used %s%s\n", t.ID, t.Name, t.Expires.Format("2006-01-02"), used, current)
		}
		return nil
	case len(args) == 2 && args[0] == "revoke":
		id, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return errors.New("token revoke needs an id from token list")
		}
		if err := c.request(http.MethodDelete, "/api/tokens/"+strconv.FormatInt(id, 10), nil, nil); err != nil {
			return err
		}
		fmt.Println("revoked")
		return nil
	}
	return errors.New("usage: persona token list | revoke <id>  (new tokens come from persona login)")
}
