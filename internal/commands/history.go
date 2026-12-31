package commands

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

const (
	historyLimit = 50
	maxHistory   = 500
)

func versionID(arg string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimPrefix(arg, "#"), 10, 64)
	if err != nil {
		return 0, errors.New("version id must be a number (see history)")
	}
	return id, nil
}

func history(s *session, args []string, _ *string) (out string, err error) {
	f, err := parseFlags(args, "", "n")
	if err != nil {
		return "", err
	}
	limit, err := f.number("n", historyLimit)
	if err != nil {
		return "", err
	}
	limit = min(max(limit, 1), maxHistory)
	if len(f.args) > 0 && f.args[0] == "show" {
		if len(f.args) != 2 {
			return "", errors.New("usage: history show <id>")
		}
		id, err := versionID(f.args[1])
		if err != nil {
			return "", err
		}
		err = s.tx(func(tx *sql.Tx) error {
			v, err := s.Store.Version(s.ctx, tx, id)
			out = v.Content
			if err == nil && v.Hash != "" {
				b, err := s.Store.Blob(s.ctx, tx, v.Hash)
				out = fmt.Sprintf("[%s, %d bytes; not text. restore %d brings it back]", b.Type, b.Size, v.ID)
				if err != nil {
					return err
				}
			}
			s.note("h", fmt.Sprintf("[#%d %s before %s]", v.ID, vpath.Show(v.Path), v.Op))
			return err
		})
		return out, err
	}
	path, err := onePath(f)
	if err != nil {
		return "", err
	}
	err = s.tx(func(tx *sql.Tx) error {
		versions, err := s.Store.History(s.ctx, tx, path, limit+1)
		if err != nil {
			return err
		}
		more := len(versions) > limit
		versions = versions[:min(len(versions), limit)]
		var b strings.Builder
		for _, v := range versions {
			fmt.Fprintf(&b, "#%d  %s  %-7s  %s  %s\n", v.ID, v.At.Format("2006-01-02 15:04Z"), v.Op, v.Conn, vpath.Show(v.Path))
		}
		if len(versions) == 0 {
			b.WriteString("no previous versions")
		}
		if more {
			fmt.Fprintf(&b, "… older versions exist; narrow the path or use -n (max %d)\n", maxHistory)
		}
		out = b.String()
		return nil
	})
	return out, err
}

func restore(s *session, args []string, _ *string) (out string, err error) {
	if len(args) != 1 {
		return "", errors.New("usage: restore <version id>")
	}
	id, err := versionID(args[0])
	if err != nil {
		return "", err
	}
	err = s.tx(func(tx *sql.Tx) error {
		v, err := s.Store.Version(s.ctx, tx, id)
		if err != nil {
			return err
		}
		rev, err := s.bringBack(tx, v)
		out = fmt.Sprintf("restored %s from #%d (v%d)", vpath.Show(v.Path), id, rev)
		return err
	})
	if err != nil {
		return "", err
	}
	return out, nil
}

func (s *session) bringBack(tx *sql.Tx, v store.Version) (int64, error) {
	if v.Hash == "" {
		return s.Store.Put(s.ctx, tx, v.Path, v.Content, s.conn, "restore")
	}
	b, err := s.Store.Blob(s.ctx, tx, v.Hash)
	if err != nil {
		return 0, err
	}
	return s.Store.PutBlob(s.ctx, tx, v.Path, b, s.conn, "restore")
}
