package commands

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/CaioSilveira63/persona/internal/vpath"
)

// readFile returns a file's content and records its version.
func (s *session) readFile(tx *sql.Tx, arg string) (string, error) {
	path, err := cleanArg(arg)
	if err != nil {
		return "", err
	}
	n, err := s.Store.Get(s.ctx, tx, path)
	if err != nil {
		return "", err
	}
	if n.Dir {
		return "", fmt.Errorf("%s is a folder; use ls", vpath.Show(path))
	}
	s.noteRev(path, n.Rev)
	if n.Hash != "" {
		return s.describe(tx, path, n.Hash)
	}
	return n.Content, nil
}

func (s *session) readFiles(args []string) (contents []string, err error) {
	err = s.tx(func(tx *sql.Tx) error {
		total := 0
		for _, a := range args {
			c, err := s.readFile(tx, a)
			if err != nil {
				return err
			}
			if total += len(c); total > maxPipe {
				return errors.New("too much content; read fewer files")
			}
			contents = append(contents, c)
		}
		return nil
	})
	return contents, err
}

// lines splits text into lines without the trailing empty one.
func lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

func cat(s *session, args []string, input *string) (string, error) {
	f, err := parseFlags(args, "n", "")
	if err != nil {
		return "", err
	}
	var contents []string
	switch {
	case len(f.args) > 0:
		if contents, err = s.readFiles(f.args); err != nil {
			return "", err
		}
		if len(f.args) == 1 {
			if err := s.look(f.args[0]); err != nil {
				return "", err
			}
		}
	case input != nil:
		contents = []string{*input}
	default:
		return "", errors.New("usage: cat [-n] file...")
	}
	var b strings.Builder
	for _, c := range contents {
		if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
			b.WriteByte('\n')
		}
		b.WriteString(c)
	}
	if !f.bools["n"] {
		return b.String(), nil
	}
	var numbered strings.Builder
	for i, l := range lines(b.String()) {
		fmt.Fprintf(&numbered, "%d\t%s\n", i+1, l)
	}
	return numbered.String(), nil
}

func head(s *session, args []string, input *string) (string, error) {
	return slice(s, args, input, false)
}
func tail(s *session, args []string, input *string) (string, error) {
	return slice(s, args, input, true)
}

func slice(s *session, args []string, input *string, fromEnd bool) (string, error) {
	// Accept the "head -5" shorthand.
	if len(args) > 0 && len(args[0]) > 1 && args[0][0] == '-' && strings.Trim(args[0][1:], "0123456789") == "" {
		args = append([]string{"-n", args[0][1:]}, args[1:]...)
	}
	f, err := parseFlags(args, "", "n")
	if err != nil {
		return "", err
	}
	count, err := f.number("n", 10)
	if err != nil {
		return "", err
	}
	var contents []string
	switch {
	case len(f.args) > 0:
		if contents, err = s.readFiles(f.args); err != nil {
			return "", err
		}
	case input != nil:
		contents = []string{*input}
	default:
		return "", errors.New("needs a file or a pipe")
	}
	var b strings.Builder
	for i, c := range contents {
		ls := lines(c)
		n := min(count, len(ls))
		if fromEnd {
			ls = ls[len(ls)-n:]
		} else {
			ls = ls[:n]
		}
		if len(contents) > 1 {
			path, _ := cleanArg(f.args[i])
			fmt.Fprintf(&b, "==> %s <==\n", vpath.Show(path))
		}
		for _, l := range ls {
			b.WriteString(l + "\n")
		}
	}
	return b.String(), nil
}
