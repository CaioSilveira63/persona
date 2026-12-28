package commands

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

func entry(n store.Node, long bool) string {
	name := vpath.Base(n.Path)
	if n.Dir {
		name += "/"
	}
	if !long {
		return name
	}
	size := "-"
	if !n.Dir {
		size = fmt.Sprintf("%dB v%d", n.Size, n.Rev)
	}
	return fmt.Sprintf("%s  %s  %s", n.Updated.Format("2006-01-02"), size, name)
}

// onePath returns the single optional path argument, defaulting to the root.
func onePath(f flags) (string, error) {
	if len(f.args) > 1 {
		return "", fmt.Errorf("takes one path")
	}
	if len(f.args) == 0 {
		return "", nil
	}
	return cleanArg(f.args[0])
}

func ls(s *session, args []string, _ *string) (out string, err error) {
	f, err := parseFlags(args, "l a 1", "")
	if err != nil {
		return "", err
	}
	path, err := onePath(f)
	if err != nil {
		return "", err
	}
	err = s.tx(func(tx *sql.Tx) error {
		n, err := s.Store.Get(s.ctx, tx, path)
		if err != nil {
			return err
		}
		if !n.Dir {
			out = entry(n, f.bools["l"])
			return nil
		}
		kids, err := s.Store.Children(s.ctx, tx, path)
		if err != nil {
			return err
		}
		var b strings.Builder
		for _, k := range kids {
			b.WriteString(entry(k, f.bools["l"]) + "\n")
		}
		out = b.String()
		s.noteIndex(tx, path)
		if path == "" {
			return s.noteProjects(tx)
		}
		return s.noteCard(tx, path)
	})
	return out, err
}

func tree(s *session, args []string, _ *string) (out string, err error) {
	f, err := parseFlags(args, "a", "L")
	if err != nil {
		return "", err
	}
	depth, err := f.number("L", 16)
	if err != nil {
		return "", err
	}
	path, err := onePath(f)
	if err != nil {
		return "", err
	}
	err = s.tx(func(tx *sql.Tx) error {
		n, err := s.Store.Get(s.ctx, tx, path)
		if err != nil {
			return err
		}
		if !n.Dir {
			return fmt.Errorf("%s is a file", vpath.Show(path))
		}
		nodes, err := s.Store.Walk(s.ctx, tx, path)
		if err != nil {
			return err
		}
		base := 0
		if path != "" {
			base = strings.Count(path, "/") + 1
		}
		var b strings.Builder
		b.WriteString(vpath.Show(path) + "\n")
		// Children follow their folder: order by path segments, not raw bytes.
		sortTree(nodes)
		for _, k := range nodes {
			level := strings.Count(k.Path, "/") - base
			if level < depth {
				b.WriteString(strings.Repeat("  ", level+1) + entry(k, false) + "\n")
			}
		}
		out = b.String()
		s.noteIndex(tx, path)
		return nil
	})
	return out, err
}
