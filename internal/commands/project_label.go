package commands

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/CaioSilveira63/persona/internal/project"
)

// Repos and dev locations are both lists of labels, each with a value.

func repos(p *project.Project) *[]project.Label     { return &p.Repos }
func locations(p *project.Project) *[]project.Label { return &p.DevLocations }

func repoAdd(s *session, f flags) (string, error) {
	if len(f.args) != 3 {
		return "", errUsage
	}
	return s.setLabel(f, repos)
}

func locationAdd(s *session, f flags) (string, error) {
	if len(f.args) != 2 && len(f.args) != 3 {
		return "", errUsage
	}
	return s.setLabel(f, locations)
}

func repoRemove(s *session, f flags) (string, error)     { return s.removeLabel(f, repos) }
func locationRemove(s *session, f flags) (string, error) { return s.removeLabel(f, locations) }

func (s *session) setLabel(f flags, field func(*project.Project) *[]project.Label) (string, error) {
	l := project.Label{Label: strings.TrimSpace(f.args[1])}
	if l.Label == "" {
		return "", errors.New("the label is empty")
	}
	if len(f.args) == 3 {
		l.Value = strings.TrimSpace(f.args[2])
	}
	return s.changeProject(f, func(p *project.Project) (string, error) {
		list := field(p)
		done := "added  "
		if i := labelIndex(*list, l.Label); i >= 0 {
			(*list)[i], done = l, "replaced  "
		} else {
			*list = append(*list, l)
		}
		return done + labelRows([]project.Label{l})[0], nil
	})
}

func (s *session) removeLabel(f flags, field func(*project.Project) *[]project.Label) (string, error) {
	if len(f.args) != 2 {
		return "", errUsage
	}
	return s.changeProject(f, func(p *project.Project) (string, error) {
		list := field(p)
		i := labelIndex(*list, strings.TrimSpace(f.args[1]))
		if i < 0 {
			return "", fmt.Errorf("no label %q; see project show <path>", clip(f.args[1], 40))
		}
		l := (*list)[i]
		*list = slices.Delete(*list, i, i+1)
		return "removed  " + labelRows([]project.Label{l})[0], nil
	})
}

func labelIndex(list []project.Label, label string) int {
	return slices.IndexFunc(list, func(l project.Label) bool { return strings.EqualFold(l.Label, label) })
}
