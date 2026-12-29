package commands

import (
	"database/sql"
	"fmt"
	"slices"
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
		n, err := s.Store.Stat(s.ctx, tx, path)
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
			b.WriteString(entry(k, f.bools["l"]))
			b.WriteByte('\n')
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
		n, err := s.Store.Stat(s.ctx, tx, path)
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
		nodes = slices.DeleteFunc(nodes, func(k store.Node) bool { return strings.Count(k.Path, "/")-base >= depth })
		// Children follow their folder: order by path segments, not raw bytes.
		sortTree(nodes)
		for _, k := range nodes {
			for range strings.Count(k.Path, "/") - base + 1 {
				b.WriteString("  ")
			}
			b.WriteString(entry(k, false))
			b.WriteByte('\n')
		}
		out = b.String()
		s.noteIndex(tx, path)
		return nil
	})
	return out, err
}
