package server

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

type webNode struct {
	Path    string    `json:"path"`
	Dir     bool      `json:"dir"`
	Updated time.Time `json:"updated"`
}

func (s *Server) webTree(w http.ResponseWriter, r *http.Request, _ int64) {
	nodes := []webNode{}
	err := s.store.Tx(r.Context(), func(tx *sql.Tx) error {
		all, err := s.store.Walk(r.Context(), tx, "")
		if err != nil {
			return err
		}
		for _, n := range all {
			// The markdown editor cannot save a project file.
			if vpath.IsProject(n.Path) {
				continue
			}
			nodes = append(nodes, webNode{n.Path, n.Dir, n.Updated})
		}
		return nil
	})
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"nodes": nodes})
}

func (s *Server) webFile(w http.ResponseWriter, r *http.Request, _ int64) {
	var n store.Node
	err := s.read(r.Context(), func(tx *sql.Tx) error {
		path, err := vpath.Clean(r.URL.Query().Get("path"))
		if err != nil {
			return err
		}
		n, err = s.store.Get(r.Context(), tx, path)
		if err == nil && n.Dir {
			err = errors.New("that is a folder")
		}
		return err
	})
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeJSON(w, http.StatusNotFound, Reply{Error: err.Error()})
	case err != nil:
		fail(w, err)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"path": n.Path, "content": n.Content, "rev": n.Rev, "updated": n.Updated})
	}
}

func (s *Server) read(ctx context.Context, fn func(*sql.Tx) error) error { return s.store.Tx(ctx, fn) }

// webSave creates a file (version 0) or overwrites the version it was read at.
func (s *Server) webSave(w http.ResponseWriter, r *http.Request, _ int64) {
	var req writeArgs
	if !readJSON(w, r, &req) {
		return
	}
	if req.Content == nil {
		fail(w, errNoContent)
		return
	}
	rev, err := s.app.Save(r.Context(), req.Path, *req.Content, req.Version, webConn)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"rev": rev})
}

// command runs a terminal command, so the browser and the agents share rules.
// Paths are passed with a leading slash, which no command reads as a flag.
func (s *Server) command(w http.ResponseWriter, r *http.Request, args ...string) {
	res, err := s.app.ExecArgs(r.Context(), args, nil, webConn)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, Reply{Output: res.Output})
}

type pathArgs struct {
	Path string `json:"path"`
}

func (s *Server) webMkdir(w http.ResponseWriter, r *http.Request, _ int64) {
	var req pathArgs
	if readJSON(w, r, &req) {
		s.command(w, r, "mkdir", "/"+req.Path)
	}
}

func (s *Server) webMove(w http.ResponseWriter, r *http.Request, _ int64) {
	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	// mv would put the source inside an existing folder; a rename must not.
	err := s.read(r.Context(), func(tx *sql.Tx) error {
		to, err := vpath.Clean(req.To)
		if err != nil {
			return err
		}
		if _, err := s.store.Get(r.Context(), tx, to); err == nil {
			return errors.New("something with that name already exists there")
		}
		return nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.command(w, r, "mv", "/"+req.From, "/"+req.To)
}

func (s *Server) webDelete(w http.ResponseWriter, r *http.Request, _ int64) {
	var req pathArgs
	if readJSON(w, r, &req) {
		s.command(w, r, "rm", "-r", "/"+req.Path)
	}
}
