package server

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

const historyShown = 200

type webVersion struct {
	ID      int64     `json:"id"`
	Path    string    `json:"path"`
	At      time.Time `json:"at"`
	By      string    `json:"by"`
	Op      string    `json:"op"`
	Content string    `json:"content,omitempty"`
	Type    string    `json:"type,omitempty"` // of a stored file, which has no content
}

func (s *Server) webHistory(w http.ResponseWriter, r *http.Request, _ int64) {
	out := []webVersion{}
	err := s.read(r.Context(), func(tx *sql.Tx) error {
		path, err := vpath.Clean(r.URL.Query().Get("path"))
		if err != nil {
			return err
		}
		versions, err := s.store.History(r.Context(), tx, path, historyShown)
		for _, v := range versions {
			out = append(out, webVersion{ID: v.ID, Path: v.Path, At: v.At, By: v.Conn, Op: v.Op})
		}
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) webVersion(w http.ResponseWriter, r *http.Request, _ int64) {
	var v store.Version
	var blob store.Blob
	err := s.read(r.Context(), func(tx *sql.Tx) error {
		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err == nil {
			v, err = s.store.Version(r.Context(), tx, id)
		}
		if err == nil && v.Hash != "" {
			blob, err = s.store.Blob(r.Context(), tx, v.Hash)
		}
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, webVersion{v.ID, v.Path, v.At, v.Conn, v.Op, v.Content, blob.Type})
}

func (s *Server) webRestore(w http.ResponseWriter, r *http.Request, _ int64) {
	var req struct {
		ID int64 `json:"id"`
	}
	if readJSON(w, r, &req) {
		s.command(w, r, "restore", strconv.FormatInt(req.ID, 10))
	}
}
