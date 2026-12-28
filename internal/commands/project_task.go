package commands

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/CaioSilveira63/persona/internal/project"
)

// selectTasks filters by status ("all" for any) and priority ("" for any), most
// important first, then oldest first.
func selectTasks(tasks []project.Task, status, priority string) []project.Task {
	var out []project.Task
	for _, t := range tasks {
		if (status == "all" || t.Status == status) && (priority == "" || t.Priority == priority) {
			out = append(out, t)
		}
	}
	slices.SortStableFunc(out, func(a, b project.Task) int {
		return cmp.Or(
			slices.Index(project.Priorities, a.Priority)-slices.Index(project.Priorities, b.Priority),
			strings.Compare(a.Created, b.Created))
	})
	return out
}

func taskRows(tasks []project.Task, status bool) []string {
	var rows []string
	for _, t := range tasks {
		row := fmt.Sprintf("%s  %-6s  ", t.Created, t.Priority)
		if status {
			row += fmt.Sprintf("%-7s  ", t.Status)
		}
		row += oneLine(t.Title)
		if t.Description != "" {
			row += "  (+ description)"
		}
		rows = append(rows, row)
	}
	return rows
}

func taskDetail(t project.Task) string {
	out := strings.Join([]string{t.Created, t.Priority, t.Status, t.Title}, "  ")
	if t.Description != "" {
		out += "\n" + t.Description
	}
	return out
}

func findTask(p *project.Project, created string) (*project.Task, error) {
	for i := range p.Tasks {
		if p.Tasks[i].Created == created {
			return &p.Tasks[i], nil
		}
	}
	return nil, fmt.Errorf("no task created at %q; copy the date and time from project task list <path> --status all", clip(created, 40))
}

func taskList(s *session, f flags) (string, error) {
	if len(f.args) != 1 {
		return "", errUsage
	}
	status, err := f.choice("status", append(slices.Clone(project.TaskStatuses), "all")...)
	if err != nil {
		return "", err
	}
	if status == "" {
		status = project.TaskStatuses[0]
	}
	priority, err := f.choice("priority", project.Priorities...)
	if err != nil {
		return "", err
	}
	return s.readProject(f, func(_ string, p project.Project) (string, error) {
		rows := taskRows(selectTasks(p.Tasks, status, priority), status == "all")
		if len(rows) == 0 {
			if status == "all" {
				return "no tasks", nil
			}
			return "no " + status + " tasks", nil
		}
		return strings.Join(rows, "\n"), nil
	})
}

func taskShow(s *session, f flags) (string, error) {
	if len(f.args) != 2 {
		return "", errUsage
	}
	return s.readProject(f, func(_ string, p project.Project) (string, error) {
		t, err := findTask(&p, f.args[1])
		if err != nil {
			return "", err
		}
		return taskDetail(*t), nil
	})
}

func taskAdd(s *session, f flags) (string, error) {
	title, err := f.text(1)
	if err != nil {
		return "", err
	}
	priority, err := f.choice("priority", project.Priorities...)
	if err != nil {
		return "", err
	}
	if priority == "" {
		priority = "normal"
	}
	return s.changeProject(f, func(p *project.Project) (string, error) {
		created := project.Unique(s.Store.Now(), func(stamp string) bool {
			return slices.ContainsFunc(p.Tasks, func(t project.Task) bool { return t.Created == stamp })
		})
		t := project.Task{Created: created, Title: title, Description: strings.TrimSpace(f.values["description"]),
			Priority: priority, Status: project.TaskStatuses[0]}
		p.Tasks = append(p.Tasks, t)
		return "added  " + taskDetail(t), nil
	})
}

func taskUpdate(s *session, f flags) (string, error) {
	if len(f.args) != 2 || len(f.values) == 0 {
		return "", errUsage
	}
	status, err := f.choice("status", project.TaskStatuses...)
	if err != nil {
		return "", err
	}
	priority, err := f.choice("priority", project.Priorities...)
	if err != nil {
		return "", err
	}
	title, retitled := f.values["title"]
	if title = strings.TrimSpace(title); retitled && title == "" {
		return "", fmt.Errorf("the title is empty")
	}
	return s.changeProject(f, func(p *project.Project) (string, error) {
		t, err := findTask(p, f.args[1])
		if err != nil {
			return "", err
		}
		t.Status = cmp.Or(status, t.Status)
		t.Priority = cmp.Or(priority, t.Priority)
		t.Title = cmp.Or(title, t.Title)
		if v, ok := f.values["description"]; ok {
			t.Description = strings.TrimSpace(v)
		}
		return "updated  " + taskDetail(*t), nil
	})
}
