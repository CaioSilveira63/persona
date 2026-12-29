package commands

import (
	"database/sql"
	"errors"
	"path"
	"strings"

	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

func find(s *session, args []string, _ *string) (out string, err error) {
	f, err := parseFlags(args, "", "name iname type maxdepth")
	if err != nil {
		return "", err
	}
	base, err := onePath(f)
	if err != nil {
		return "", err
	}
	depth, err := f.number("maxdepth", 16)
	if err != nil {
		return "", err
	}
	kind := f.values["type"]
	if kind != "" && kind != "f" && kind != "d" {
		return "", errors.New("-type is f or d")
	}
	glob, fold := f.values["name"], false
	if v, ok := f.values["iname"]; ok {
		glob, fold = strings.ToLower(v), true
	}
	if _, err := path.Match(glob, ""); err != nil {
		return "", errors.New("bad glob")
	}
	err = s.tx(func(tx *sql.Tx) error {
		start, err := s.Store.Stat(s.ctx, tx, base)
		if err != nil {
			return err
		}
		nodes := []store.Node{start}
		if start.Dir {
			if nodes, err = s.Store.Walk(s.ctx, tx, base); err != nil {
				return err
			}
		}
		var b strings.Builder
		for _, n := range nodes {
			rel := strings.TrimPrefix(strings.TrimPrefix(n.Path, base), "/")
			name := vpath.Base(n.Path)
			if fold {
				name = strings.ToLower(name)
			}
			if strings.Count(rel, "/") >= depth || (kind == "f" && n.Dir) || (kind == "d" && !n.Dir) {
				continue
			}
			if ok, _ := path.Match(glob, name); glob != "" && !ok {
				continue
			}
			b.WriteString(vpath.Show(n.Path))
			if n.Dir {
				b.WriteByte('/')
			}
			b.WriteByte('\n')
		}
		out = b.String()
		return nil
	})
	return out, err
}
