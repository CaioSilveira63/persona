package server

import (
	"cmp"
	"database/sql"
	"net/http"
	"slices"
	"time"

	"github.com/CaioSilveira63/persona/internal/project"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

// webProject is a project as the browser lists it. A project.json that does not
// parse leaves Project nil, so the item carries only its path, time and error.
type webProject struct {
	Path    string    `json:"path"`
	Updated time.Time `json:"updated"`
	*project.Project
	Error string `json:"error,omitempty"`
}

// webProjects lists every project of the tree, last changed first.
func (s *Server) webProjects(w http.ResponseWriter, r *http.Request, _ int64) {
	projects := []webProject{}
	err := s.store.Tx(r.Context(), func(tx *sql.Tx) error {
		all, err := s.store.Walk(r.Context(), tx, "")
		if err != nil {
			return err
		}
		var files []store.Node
		for _, n := range all {
			if !n.Dir && vpath.IsProject(n.Path) {
				files = append(files, n)
			}
		}
		slices.SortFunc(files, func(a, b store.Node) int { return cmp.Compare(b.Rev, a.Rev) })
		for _, n := range files {
			f, err := s.store.Get(r.Context(), tx, n.Path)
			if err != nil {
				return err
			}
			item := webProject{Path: vpath.Parent(n.Path), Updated: n.Updated}
			p, err := project.Parse(f.Content)
			if err != nil {
				item.Error = err.Error()
			} else {
				item.Project = &p
			}
			projects = append(projects, item)
		}
		return nil
	})
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}
