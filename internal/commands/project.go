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

// projectActions maps each action to whether it changes data.
var projectActions = map[string]bool{
	"list": false, "show": false, "create": true, "update": true,
	"task list": false, "task show": false, "task add": true, "task update": true,
	"decision list": false, "decision add": true, "decision remove": true,
	"repo add": true, "repo remove": true,
	"dev-location add": true, "dev-location remove": true,
}

var projectOptions = map[string]string{
	"list":        "status dev-location",
	"update":      "description now status",
	"task list":   "status priority",
	"task add":    "description priority",
	"task update": "title description priority status",
}

var projectHandlers = map[string]func(*session, flags) (string, error){
	"list": projectList, "show": projectShow, "create": projectCreate, "update": projectUpdate,
	"task list": taskList, "task show": taskShow, "task add": taskAdd, "task update": taskUpdate,
	"decision list": decisionList, "decision add": decisionAdd, "decision remove": decisionRemove,
	"repo add": repoAdd, "repo remove": repoRemove,
	"dev-location add": locationAdd, "dev-location remove": locationRemove,
}

func projectCmd(s *session, args []string, input *string) (string, error) {
	action, rest := args[0], args[1:]
	if _, ok := projectActions[action]; !ok {
		action, rest = action+" "+rest[0], rest[1:]
	}
	usage := projectUsage(action)
	if input != nil {
		return "", errors.New("texts are quoted arguments, not input\n" + usage)
	}
	f, err := parseFlags(rest, "", projectOptions[action])
	if err != nil {
		return "", fmt.Errorf("%w (quote each text; put -- before one that starts with -)\n%s", err, usage)
	}
	out, err := projectHandlers[action](s, f)
	if errors.Is(err, errUsage) {
		err = errors.New(usage)
	}
	return out, err
}

// errUsage is replaced by the usage of the action.
var errUsage = errors.New("usage")

// projectPath reads the path argument, accepting the project.json itself.
func projectPath(f flags) (string, error) {
	if len(f.args) == 0 {
		return "", errUsage
	}
	p, err := cleanArg(f.args[0])
	if err != nil {
		return "", err
	}
	if vpath.IsProject(p) {
		p = vpath.Parent(p)
	}
	return p, nil
}

// text joins the arguments from i on, so an unquoted text still works.
func (f flags) text(i int) (string, error) {
	if len(f.args) <= i {
		return "", errUsage
	}
	t := strings.TrimSpace(strings.Join(f.args[i:], " "))
	if t == "" {
		return "", errors.New("the text is empty")
	}
	return t, nil
}

// choice returns an option limited to a fixed set, or "" when absent.
func (f flags) choice(name string, allowed ...string) (string, error) {
	v, ok := f.values[name]
	if ok && !slices.Contains(allowed, v) {
		return "", fmt.Errorf("--%s must be %s", name, strings.Join(allowed, ", "))
	}
	return v, nil
}

func (s *session) loadProject(tx *sql.Tx, dir string) (project.Project, error) {
	n, err := s.Store.Get(s.ctx, tx, vpath.Join(dir, vpath.ProjectFile))
	if errors.Is(err, store.ErrNotFound) || err == nil && n.Dir {
		return project.Project{}, fmt.Errorf("%s is not a project; see project list, or project create %s '<description>'", vpath.Show(dir), vpath.Show(dir))
	}
	if err != nil {
		return project.Project{}, err
	}
	return project.Parse(n.Content)
}

func (s *session) saveProject(tx *sql.Tx, dir string, p project.Project) error {
	content, err := p.Encode()
	if err != nil {
		return err
	}
	_, err = s.Store.Put(s.ctx, tx, vpath.Join(dir, vpath.ProjectFile), content, s.conn, "project")
	return err
}

// readProject runs fn on the project named by the first argument.
func (s *session) readProject(f flags, fn func(dir string, p project.Project) (string, error)) (out string, err error) {
	dir, err := projectPath(f)
	if err != nil {
		return "", err
	}
	err = s.tx(func(tx *sql.Tx) error {
		p, err := s.loadProject(tx, dir)
		if err != nil {
			return err
		}
		out, err = fn(dir, p)
		return err
	})
	return out, err
}

// changeProject reads, changes and saves in one transaction, so agents working
// at the same time do not overwrite each other.
func (s *session) changeProject(f flags, fn func(p *project.Project) (string, error)) (out string, err error) {
	dir, err := projectPath(f)
	if err != nil {
		return "", err
	}
	err = s.tx(func(tx *sql.Tx) error {
		p, err := s.loadProject(tx, dir)
		if err != nil {
			return err
		}
		if out, err = fn(&p); err != nil {
			return err
		}
		return s.saveProject(tx, dir, p)
	})
	if err != nil {
		return "", err
	}
	return vpath.Show(dir) + "\n" + out, nil
}

func projectShow(s *session, f flags) (string, error) {
	if len(f.args) != 1 {
		return "", errUsage
	}
	return s.readProject(f, func(dir string, p project.Project) (string, error) { return card(dir, p), nil })
}

func projectCreate(s *session, f flags) (string, error) {
	dir, err := projectPath(f)
	if err != nil {
		return "", err
	}
	description, err := f.text(1)
	if err != nil {
		return "", err
	}
	if dir == "" {
		return "", errors.New("the root cannot be a project; give a folder")
	}
	p := project.Project{Description: description, Status: project.Statuses[0]}
	err = s.tx(func(tx *sql.Tx) error {
		_, err := s.Store.Get(s.ctx, tx, vpath.Join(dir, vpath.ProjectFile))
		if err == nil {
			return fmt.Errorf("%s is already a project; use project update", vpath.Show(dir))
		}
		if !errors.Is(err, store.ErrNotFound) {
			return err
		}
		return s.saveProject(tx, dir, p)
	})
	if err != nil {
		return "", err
	}
	return "created " + vpath.Show(dir) + "\n" + cardHead(p), nil
}

func projectUpdate(s *session, f flags) (string, error) {
	if len(f.args) != 1 || len(f.values) == 0 {
		return "", errUsage
	}
	status, err := f.choice("status", project.Statuses...)
	if err != nil {
		return "", err
	}
	return s.changeProject(f, func(p *project.Project) (string, error) {
		if status != "" {
			p.Status = status
		}
		if v, ok := f.values["description"]; ok {
			p.Description = strings.TrimSpace(v)
		}
		if v, ok := f.values["now"]; ok {
			p.Now = nil // an empty text clears it
			if v = strings.TrimSpace(v); v != "" {
				p.Now = &project.Now{At: project.Stamp(s.Store.Now()), Text: v}
			}
		}
		return cardHead(*p), nil
	})
}
