package commands

import (
	"fmt"
	"slices"
	"strings"

	"github.com/CaioSilveira63/persona/internal/project"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

// The card shows this many items of each list and says how to see the rest.
const (
	cardTasks     = 20
	cardDecisions = 10
)

// oneLine keeps a text with line breaks inside its row.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func projectLine(dir string, p project.Project) string {
	parts := []string{vpath.Show(dir)}
	if p.Now != nil {
		parts = append(parts, day(p.Now.At))
	}
	if p.Status != project.Statuses[0] {
		parts = append(parts, "("+p.Status+")")
	}
	if len(p.DevLocations) > 0 {
		var labels []string
		for _, l := range p.DevLocations {
			labels = append(labels, l.Label)
		}
		parts = append(parts, "["+strings.Join(labels, ", ")+"]")
	}
	if p.Now != nil {
		parts = append(parts, oneLine(p.Now.Text))
	} else {
		parts = append(parts, oneLine(p.Description))
	}
	return strings.Join(parts, "  ")
}

func day(stamp string) string {
	date, _, _ := strings.Cut(stamp, "T")
	return date
}

// cardHead is the part of the card project update changes.
func cardHead(p project.Project) string {
	out := p.Description + "\nStatus: " + p.Status
	if p.Now != nil {
		out += fmt.Sprintf("\nNow (%s): %s", day(p.Now.At), p.Now.Text)
	}
	return out
}

func card(dir string, p project.Project) string {
	var b strings.Builder
	b.WriteString(cardHead(p) + "\n")
	section := func(title string, rows []string) {
		if len(rows) > 0 {
			b.WriteString(title + "\n  " + strings.Join(rows, "\n  ") + "\n")
		}
	}
	section("Repos", labelRows(p.Repos))
	section("Dev locations", labelRows(p.DevLocations))
	open := selectTasks(p.Tasks, project.TaskStatuses[0], "")
	section("Open tasks", limited(taskRows(open, false), cardTasks, "project task list "+quotePath(dir)))
	section("Decisions", limited(decisionRows(p.Decisions), cardDecisions, "project decision list "+quotePath(dir)))
	return b.String()
}

func limited(rows []string, limit int, command string) []string {
	if len(rows) <= limit {
		return rows
	}
	return append(slices.Clone(rows[:limit]), fmt.Sprintf("… %d more: %s", len(rows)-limit, command))
}

// quotePath renders a path so it can be pasted into a command.
func quotePath(p string) string {
	p = vpath.Show(p)
	if !strings.ContainsAny(p, " '\"$`*?&;|<>(){}[]#!~") {
		return p
	}
	return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'"
}

func labelRows(list []project.Label) []string {
	var rows []string
	for _, l := range list {
		rows = append(rows, strings.TrimSpace(l.Label+"  "+l.Value))
	}
	return rows
}
