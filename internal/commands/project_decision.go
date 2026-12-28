package commands

import (
	"fmt"
	"slices"
	"strings"

	"github.com/CaioSilveira63/persona/internal/project"
)

// decisionRows lists the newest first.
func decisionRows(decisions []project.Decision) []string {
	var rows []string
	for _, d := range slices.Backward(decisions) {
		rows = append(rows, d.Created+"  "+oneLine(d.Text))
	}
	return rows
}

func decisionList(s *session, f flags) (string, error) {
	if len(f.args) != 1 {
		return "", errUsage
	}
	return s.readProject(f, func(_ string, p project.Project) (string, error) {
		if len(p.Decisions) == 0 {
			return "no decisions", nil
		}
		return strings.Join(decisionRows(p.Decisions), "\n"), nil
	})
}

func decisionAdd(s *session, f flags) (string, error) {
	text, err := f.text(1)
	if err != nil {
		return "", err
	}
	return s.changeProject(f, func(p *project.Project) (string, error) {
		created := project.Unique(s.Store.Now(), func(stamp string) bool {
			return slices.ContainsFunc(p.Decisions, func(d project.Decision) bool { return d.Created == stamp })
		})
		p.Decisions = append(p.Decisions, project.Decision{Created: created, Text: text})
		return "added  " + created + "  " + text, nil
	})
}

func decisionRemove(s *session, f flags) (string, error) {
	if len(f.args) != 2 {
		return "", errUsage
	}
	return s.changeProject(f, func(p *project.Project) (string, error) {
		i := slices.IndexFunc(p.Decisions, func(d project.Decision) bool { return d.Created == f.args[1] })
		if i < 0 {
			return "", fmt.Errorf("no decision created at %q; copy the date and time from project decision list <path>", clip(f.args[1], 40))
		}
		d := p.Decisions[i]
		p.Decisions = slices.Delete(p.Decisions, i, i+1)
		return "removed  " + d.Created + "  " + d.Text, nil
	})
}
