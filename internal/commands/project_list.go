package commands

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/CaioSilveira63/persona/internal/project"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

// maxListed bounds the projects ls / adds.
const maxListed = 30

func projectList(s *session, f flags) (out string, err error) {
	dir, err := onePath(f)
	if err != nil {
		return "", err
	}
	status, err := f.choice("status", append(slices.Clone(project.Statuses), "all")...)
	if err != nil {
		return "", err
	}
	if status == "" {
		status = project.Statuses[0]
	}
	location, located := f.values["dev-location"]
	err = s.tx(func(tx *sql.Tx) error {
		if n, err := s.Store.Get(s.ctx, tx, dir); err != nil {
			return err
		} else if !n.Dir {
			return fmt.Errorf("%s is a file", vpath.Show(dir))
		}
		lines, err := s.projectLines(tx, dir, func(p project.Project) bool {
			return (status == "all" || p.Status == status) &&
				(!located || slices.ContainsFunc(p.DevLocations, func(l project.Label) bool { return strings.EqualFold(l.Label, location) }))
		})
		if len(lines) == 0 {
			lines = []string{"no projects match"}
			if status != "all" {
				lines[0] = "no " + status + " projects match (--status all shows every one)"
			}
		}
		out = strings.Join(lines, "\n")
		return err
	})
	return out, err
}

// projectLines renders the projects at or below dir, last changed first. A file
// that cannot be read is listed as such.
func (s *session) projectLines(tx *sql.Tx, dir string, keep func(project.Project) bool) ([]string, error) {
	nodes, err := s.Store.Walk(s.ctx, tx, dir)
	if err != nil {
		return nil, err
	}
	nodes = slices.DeleteFunc(nodes, func(n store.Node) bool { return n.Dir || !vpath.IsProject(n.Path) })
	slices.SortFunc(nodes, func(a, b store.Node) int { return int(b.Rev - a.Rev) })
	var lines []string
	for _, n := range nodes {
		folder := vpath.Parent(n.Path)
		p, err := s.loadProject(tx, folder)
		switch {
		case s.ctx.Err() != nil:
			return nil, errors.New("command took too long; narrow it")
		case err != nil:
			lines = append(lines, vpath.Show(folder)+"  "+err.Error())
		case keep(p):
			lines = append(lines, projectLine(folder, p))
		}
	}
	return lines, nil
}

// noteProjects attaches the active projects to a listing of the root.
func (s *session) noteProjects(tx *sql.Tx) error {
	lines, err := s.projectLines(tx, "", func(p project.Project) bool { return p.Status == project.Statuses[0] })
	if err != nil || len(lines) == 0 {
		return err
	}
	if more := len(lines) - maxListed; more > 0 {
		lines = append(lines[:maxListed], fmt.Sprintf("… %d more: project list", more))
	}
	s.note("projects", "--- active projects ---\n"+strings.Join(lines, "\n"))
	return nil
}

// noteCard attaches the card of dir when it is a project.
func (s *session) noteCard(tx *sql.Tx, dir string) error {
	n, err := s.Store.Get(s.ctx, tx, vpath.Join(dir, vpath.ProjectFile))
	if errors.Is(err, store.ErrNotFound) || err == nil && n.Dir {
		return nil
	}
	if err != nil {
		return err
	}
	text := ""
	if p, err := project.Parse(n.Content); err != nil {
		text = err.Error()
	} else {
		text = card(dir, p)
	}
	s.note("p:"+dir, "--- project ---\n"+text)
	return nil
}
