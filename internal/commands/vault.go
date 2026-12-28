package commands

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/CaioSilveira63/persona/internal/vault"
)

const maxWarned = 5

func vaultCmd(s *session, args []string, input *string) (string, error) {
	sub, args := args[0], args[1:]
	if sub == "list" {
		if len(args) > 0 {
			return "", errors.New("usage: vault list  (filter with | grep)")
		}
		return s.vaultList()
	}
	if len(args) == 0 {
		return "", fmt.Errorf("usage: vault %s <name>", sub)
	}
	name, err := vault.Parse(args[0])
	if err != nil {
		return "", err
	}
	// Messages never echo arguments: one of them may be the value.
	if sub == "set" {
		return s.vaultSet(name, args[1:], input)
	}
	if len(args) != 1 {
		return "", fmt.Errorf("usage: vault %s <name>", sub)
	}
	switch sub {
	case "get":
		return s.Vault.Get(s.ctx, name, s.conn)
	case "link":
		err = s.tx(func(tx *sql.Tx) error { _, err := s.Store.GetSecret(s.ctx, tx, name); return err })
		if err != nil {
			return "", err
		}
		return s.BaseURL + "/reveal/" + name, nil
	}
	err = s.tx(func(tx *sql.Tx) error { return s.Store.DeleteSecret(s.ctx, tx, name) })
	if err != nil {
		return "", err
	}
	if err := s.Store.Audit(s.ctx, s.conn, "vault.rm", name); err != nil {
		return "", err
	}
	return "removed " + vault.Prefix + name + "; update the files that mention it", nil
}

// piped drops the line break a pipe or heredoc appends to a one-line value. A
// multi-line value, such as a private key, keeps its final one.
func piped(input string) string {
	value := strings.TrimRight(input, "\r\n")
	if strings.Contains(value, "\n") {
		return value + "\n"
	}
	return value
}

const vaultSetUsage = "usage: vault set <name> [-d '<description>'] '<value>' (one quoted argument, or a <<'EOF' heredoc)"

// vaultSetArgs splits the description option from the value.
func vaultSetArgs(args []string) (description string, values []string, err error) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-d":
			if i+1 == len(args) {
				return "", nil, errors.New(vaultSetUsage)
			}
			i++
			description = args[i]
		case "--":
			return description, append(values, args[i+1:]...), nil
		default:
			values = append(values, args[i])
		}
	}
	return description, values, nil
}

func (s *session) vaultSet(name string, args []string, input *string) (string, error) {
	description, values, err := vaultSetArgs(args)
	if err != nil {
		return "", err
	}
	var value string
	switch {
	case len(values) == 1 && input == nil:
		value = values[0]
	case len(values) == 0 && input != nil:
		value = piped(*input)
	default:
		return "", errors.New(vaultSetUsage)
	}
	var leaked []string
	err = s.tx(func(tx *sql.Tx) error {
		if err := s.Vault.Set(s.ctx, tx, name, description, value); err != nil {
			return err
		}
		guarded := vault.GuardedValue(value)
		if guarded == "" {
			return nil
		}
		nodes, err := s.Store.Walk(s.ctx, tx, "")
		if err != nil {
			return err
		}
		for _, node := range nodes {
			if node.Dir || len(leaked) >= maxWarned {
				continue
			}
			full, err := s.Store.Get(s.ctx, tx, node.Path)
			if err != nil {
				return err
			}
			if slices.ContainsFunc(vault.Forms(guarded), func(form string) bool { return strings.Contains(full.Content, form) }) {
				leaked = append(leaked, "/"+node.Path)
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if err := s.Store.Audit(s.ctx, s.conn, "vault.set", name); err != nil {
		return "", err
	}
	out := fmt.Sprintf("stored vault:%s. Refer to it as vault:%s where the tree needs it, never the value.", name, name)
	if len(leaked) > 0 {
		out += "\nWARNING: the value is already written in " + strings.Join(leaked, ", ") + " — replace it with the reference."
	}
	return out, nil
}

func (s *session) vaultList() (out string, err error) {
	err = s.tx(func(tx *sql.Tx) error {
		entries, err := s.Store.Secrets(s.ctx, tx)
		var b strings.Builder
		for _, e := range entries {
			fmt.Fprintf(&b, "%s  %s\n", e.Name, e.Description)
		}
		if out = b.String(); out == "" {
			out = "no vault entries"
		}
		return err
	})
	return out, err
}
