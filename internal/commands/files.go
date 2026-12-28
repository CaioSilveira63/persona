package commands

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

func mkdir(s *session, args []string, _ *string) (string, error) {
	f, err := parseFlags(args, "p", "")
	if err != nil {
		return "", err
	}
	if len(f.args) == 0 {
		return "", errors.New("usage: mkdir [-p] folder...")
	}
	var b strings.Builder
	err = s.tx(func(tx *sql.Tx) error {
		for _, a := range f.args {
			p, err := cleanArg(a)
			if err != nil {
				return err
			}
			if p == "" {
				return errors.New("the root already exists")
			}
			if s.Store.Guard != nil {
				if err := s.Store.Guard(s.ctx, tx, p); err != nil {
					return err
				}
			}
			if err := s.Store.Mkdir(s.ctx, tx, p, f.bools["p"]); err != nil {
				return err
			}
			b.WriteString("created " + vpath.Show(p) + "/\n")
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return b.String(), nil
}

func mv(s *session, args []string, _ *string) (out string, err error) {
	f, err := parseFlags(args, "", "")
	if err != nil {
		return "", err
	}
	if len(f.args) != 2 {
		return "", errors.New("usage: mv source destination")
	}
	src, err := cleanArg(f.args[0])
	if err != nil {
		return "", err
	}
	dst, err := cleanArg(f.args[1])
	if err != nil {
		return "", err
	}
	err = s.tx(func(tx *sql.Tx) error {
		to, err := s.Store.Move(s.ctx, tx, src, dst, s.conn)
		if err != nil {
			return err
		}
		out = fmt.Sprintf("moved %s -> %s", vpath.Show(src), vpath.Show(to))
		updated, skipped, err := s.relink(tx, src, to)
		if updated > 0 {
			out += fmt.Sprintf("\nupdated links in %d file(s)", updated)
		}
		if len(skipped) > 0 {
			out += "\nlinks NOT updated in " + strings.Join(skipped, ", ")
		}
		return err
	})
	if err != nil {
		return "", err
	}
	return out, nil
}

func rm(s *session, args []string, _ *string) (string, error) {
	f, err := parseFlags(args, "r f R", "")
	if err != nil {
		return "", err
	}
	if len(f.args) == 0 {
		return "", errors.New("usage: rm [-r] path...")
	}
	var b strings.Builder
	err = s.tx(func(tx *sql.Tx) error {
		for _, a := range f.args {
			p, err := cleanArg(a)
			if err != nil {
				return err
			}
			err = s.Store.Remove(s.ctx, tx, p, s.conn, f.bools["r"] || f.bools["R"])
			if f.bools["f"] && errors.Is(err, store.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, "removed %s (files stay in history for 90 days)\n", vpath.Show(p))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return b.String(), nil
}
