package server

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/CaioSilveira63/persona/internal/project"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

type webNode struct {
	Path string `json:"path"`
	Dir  bool   `json:"dir,omitempty"`
}

// webProject is a project as the browser lists it. A project.json that does not
// parse leaves Project nil, so the item carries only its path, time and error.
type webProject struct {
	Path    string    `json:"path"`
	Updated time.Time `json:"updated"`
	*project.Project
	Error string `json:"error,omitempty"`
}

type webTreeReply struct {
	Rev      int64        `json:"rev"`
	Nodes    []webNode    `json:"nodes"`
	Projects []webProject `json:"projects"` // last changed first
}

// webTree sends the whole tree, or nothing when it is still at the revision the
// browser already has.
func (s *Server) webTree(w http.ResponseWriter, r *http.Request, _ int64) {
	known, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	out := webTreeReply{Nodes: []webNode{}, Projects: []webProject{}}
	err := s.read(r.Context(), func(tx *sql.Tx) (err error) {
		if out.Rev, err = s.store.Revision(r.Context(), tx); err != nil || out.Rev == known {
			return err
		}
		return s.fillTree(r.Context(), tx, &out)
	})
	switch {
	case err != nil:
		serverError(w, err)
	case out.Rev == known:
		w.WriteHeader(http.StatusNoContent)
	default:
		writeJSON(w, http.StatusOK, out)
	}
}

func (s *Server) fillTree(ctx context.Context, tx *sql.Tx, out *webTreeReply) error {
	all, err := s.store.Walk(ctx, tx, "")
	if err != nil {
		return err
	}
	for _, n := range all {
		// The markdown editor cannot save a project file.
		if !vpath.IsProject(n.Path) {
			out.Nodes = append(out.Nodes, webNode{n.Path, n.Dir})
		}
	}
	return s.store.Projects(ctx, tx, "", func(n store.Node) error {
		item := webProject{Path: vpath.Parent(n.Path), Updated: n.Updated}
		if p, err := project.Parse(n.Content); err != nil {
			item.Error = err.Error()
		} else {
			item.Project = &p
		}
		out.Projects = append(out.Projects, item)
		return nil
	})
}
