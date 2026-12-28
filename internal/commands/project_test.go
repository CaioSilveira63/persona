package commands

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CaioSilveira63/persona/internal/project"
)

// Stamps follow the user's zone, not UTC.
func init() { project.Zone = time.FixedZone("", -3*3600) }

// at fixes the clock, given in UTC.
func at(a *App, stamp string) {
	t, err := time.Parse("2006-01-02T15:04:05", stamp)
	if err != nil {
		panic(err)
	}
	a.Store.Now = func() time.Time { return t }
}

func lacks(t *testing.T, out string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if strings.Contains(out, p) {
			t.Fatalf("unexpected %q in:\n%s", p, out)
		}
	}
}

func TestProjectLifecycle(t *testing.T) {
	a, _ := newApp(t)
	at(a, "2026-12-24T01:30:00") // still the 23rd in the test zone
	has(t, run(t, a, "project create /personal/dash 'Smart display'"), "created /personal/dash", "Smart display", "Status: active")
	fail(t, a, "project create /personal/dash 'Again'", "already a project")
	fail(t, a, "project create / 'Root'", "root cannot")
	fail(t, a, "project create /x", "usage: project create")
	has(t, run(t, a, "project update /personal/dash --now 'Redesigning the UI'"), "Now (2026-12-23): Redesigning the UI")
	fail(t, a, "project update /personal/dash", "usage: project update")
	fail(t, a, "project update /personal/dash --status finished", "active, paused, done")
	fail(t, a, "project update /personal --now x", "not a project")
	has(t, run(t, a, "project repo add /personal/dash android https://u:p@example.com/a.git"), "added  android  https://u:p@example.com/a.git")
	has(t, run(t, a, "project repo add /personal/dash Android https://example.com/b"), "replaced")
	has(t, run(t, a, "project dev-location add /personal/dash macbook '~/dev/dash'"), "added  macbook  ~/dev/dash")
	run(t, a, "project dev-location add /personal/dash laptop")
	has(t, run(t, a, "ls /"), "--- active projects ---\n/personal/dash  2026-12-23  [macbook, laptop]  Redesigning the UI")

	card := run(t, a, "project show /personal/dash")
	has(t, card, "Repos\n  Android  https://example.com/b", "macbook  ~/dev/dash")
	lacks(t, card, "u:p@", "Open tasks", "Decisions")
	has(t, run(t, a, "ls /personal/dash"), "project.json", "--- project ---\n"+strings.TrimSpace(card))
	lacks(t, run(t, a, "ls /personal"), "--- project ---", "active projects")

	run(t, a, "project repo remove /personal/dash android")
	fail(t, a, "project repo remove /personal/dash android", "no label")
	run(t, a, "project dev-location remove /personal/dash laptop")
	lacks(t, run(t, a, "project show /personal/dash/project.json"), "Repos", "laptop")

	run(t, a, "project update /personal/dash --status done")
	lacks(t, run(t, a, "ls /"), "active projects")
	has(t, run(t, a, "project list"), "no active projects match")
	has(t, run(t, a, "project list / --status all"), "/personal/dash  2026-12-23  (done)")
	has(t, run(t, a, "project list --status done --dev-location MacBook"), "/personal/dash")
	lacks(t, run(t, a, "project list --status done --dev-location other"), "/personal/dash")
	fail(t, a, "project list /nowhere", "not found")
	lacks(t, run(t, a, "project update /personal/dash --now ''"), "Now")
}

func TestProjectListOrder(t *testing.T) {
	a, _ := newApp(t)
	run(t, a, "project create /a A; project create /b/c C; project create /d D; project update /a --now 'latest'")
	if out := run(t, a, "project list"); out != "/a  "+today(a)+"  latest\n/d  D\n/b/c  C\n" {
		t.Fatal(out)
	}
	if out := run(t, a, "project list /b"); out != "/b/c  C\n" {
		t.Fatal(out)
	}
	for i := range maxListed {
		run(t, a, fmt.Sprintf("project create /many/p%d text", i))
	}
	has(t, run(t, a, "ls /"), "… 3 more: project list")
}

func today(a *App) string {
	return a.Store.Now().In(project.Zone).Format("2006-01-02")
}

func TestProjectTasks(t *testing.T) {
	a, _ := newApp(t)
	at(a, "2026-12-23T17:32:05")
	run(t, a, "project create /p 'A project'")
	has(t, run(t, a, "project task list /p"), "no open tasks")
	has(t, run(t, a, "project task add /p 'First'"), "/p\nadded  2026-12-23T14:32:05  normal  open  First")
	has(t, run(t, a, "project task add /p 'Second' --priority high --description 'It costs $5?'"), "14:32:06", "It costs $5?")
	run(t, a, "project task add /p Not quoted at all --priority=low")
	out := run(t, a, "project task list /p")
	if out != "2026-12-23T14:32:06  high    Second  (+ description)\n2026-12-23T14:32:05  normal  First\n2026-12-23T14:32:07  low     Not quoted at all\n" {
		t.Fatal(out)
	}
	has(t, run(t, a, "ls /p"), "Open tasks\n  2026-12-23T14:32:06  high    Second")
	has(t, run(t, a, "project task show /p 2026-12-23T14:32:06"), "It costs $5?")
	has(t, run(t, a, "project task update /p 2026-12-23T14:32:06 --status done --title 'Second one'"), "done  Second one", "It costs $5?")
	lacks(t, run(t, a, "project task list /p"), "Second")
	has(t, run(t, a, "project task list /p --status all"), "done     Second one")
	has(t, run(t, a, "project task list /p --priority low"), "Not quoted")
	lacks(t, run(t, a, "project task list /p --priority low"), "First")
	fail(t, a, "project task update /p 2020-01-01T00:00:00 --status done", "copy the date and time")
	fail(t, a, "project task update /p 2026-12-23T14:32:06", "usage: project task update")
	fail(t, a, "project task update /p 2026-12-23T14:32:06 --status closed", "open, done, dropped")
	fail(t, a, "project task add /p x --priority urgent", "high, normal, low")
	fail(t, a, "project task add /p '- dash'", "put -- before")
	has(t, run(t, a, "project task add /p -- '- dash'"), "- dash")
	fail(t, a, "project task add /p <<'EOF'\ntext\nEOF", "quoted arguments")
	for i := range cardTasks {
		run(t, a, fmt.Sprintf("project task add /p t%d", i))
	}
	has(t, run(t, a, "ls /p"), "… 3 more: project task list /p")
}

func TestProjectDecisions(t *testing.T) {
	a, _ := newApp(t)
	at(a, "2026-12-23T18:02:10")
	run(t, a, "project create '/my p' 'A project'")
	has(t, run(t, a, "project decision list '/my p'"), "no decisions")
	run(t, a, "project decision add '/my p' 'Not pure Material'; project decision add '/my p' \"two\nlines\"")
	out := run(t, a, "project decision list '/my p'")
	if out != "2026-12-23T15:02:11  two lines\n2026-12-23T15:02:10  Not pure Material\n" {
		t.Fatal(out)
	}
	has(t, run(t, a, "project decision remove '/my p' 2026-12-23T15:02:10"), "removed", "Not pure Material")
	fail(t, a, "project decision remove '/my p' 2026-12-23T15:02:10", "no decision")
	for i := range cardDecisions {
		run(t, a, fmt.Sprintf("project decision add '/my p' d%d", i))
	}
	has(t, run(t, a, "ls '/my p'"), "… 1 more: project decision list '/my p'")
}

func TestProjectHelpAndAccess(t *testing.T) {
	a, _ := newApp(t)
	has(t, run(t, a, "help"), "project list", "help [command]")
	has(t, run(t, a, "help project"), "project create", "help project task")
	has(t, run(t, a, "help project task"), "project task add <path> <title>", "Example")
	for _, topic := range []string{"decision", "repo", "dev-location"} {
		has(t, run(t, a, "help project "+topic), "project "+topic+" add <path>", "Example")
	}
	has(t, run(t, a, "help vault"), "vault set <name>")
	has(t, run(t, a, "help ls"), "ls [-l]")
	fail(t, a, "help nope", "unknown command")
	fail(t, a, "project", "usage")
	fail(t, a, "project task", "project task add <path>")
	fail(t, a, "project task remove /p x", "project task update")
	fail(t, a, "project nope", "project create")
	for action, mutates := range projectActions {
		if projectHandlers[action] == nil || !strings.HasPrefix(projectUsage(action), "usage: project "+action) {
			t.Fatalf("%s: %s", action, projectUsage(action))
		}
		_, err := a.Exec(context.Background(), "project "+action+" /none x y", "t", false)
		if err == nil || strings.Contains(err.Error(), "use the run tool") != mutates {
			t.Fatalf("%s through read: %v", action, err)
		}
	}
}

func TestProjectFileIsANode(t *testing.T) {
	a, _ := newApp(t)
	ctx := context.Background()
	run(t, a, "project create /p 'See [notes](/n/a.md)' && mkdir /n")
	put(t, a, "/n/a.md", "x")
	if _, err := a.Write(ctx, "/q/project.json", "{}", 0, "t"); err == nil || !strings.Contains(err.Error(), "help project") {
		t.Fatal(err)
	}
	if _, err := a.Edit(ctx, "/p/project.json", "See", "Look", false, 0, "t"); err == nil || !strings.Contains(err.Error(), "help project") {
		t.Fatal(err)
	}
	has(t, run(t, a, "cat /p/project.json"), `"description": "See [notes](/n/a.md)"`)
	has(t, run(t, a, "grep -r notes /p"), "/p/project.json:")
	run(t, a, `project task add /p 'Say "hi" to <b> & [x](/n/a.md)'`)
	has(t, run(t, a, "mv /n /m"), "updated links in 1 file(s)")
	has(t, run(t, a, "project show /p"), "[notes](/m/a.md)", `Say "hi" to <b> & [x](/m/a.md)`)

	fail(t, a, "mv /m/a.md /m/project.json", "keeps its name")
	fail(t, a, "mv /p/project.json /p/x.md", "keeps its name")
	fail(t, a, "mkdir /m/project.json", "project.json")
	run(t, a, "mv /p/project.json /m")
	has(t, run(t, a, "project list"), "/m  See")
	run(t, a, "mv /m /z && rm /z/project.json")
	has(t, run(t, a, "project list"), "no active projects")
	id := regexp.MustCompile(`#(\d+)  \S+ \S+  rm `).FindStringSubmatch(run(t, a, "history /z"))
	run(t, a, "restore "+id[1])
	has(t, run(t, a, "project show /z"), "See", "Say")
}

func TestProjectVaultGuard(t *testing.T) {
	a, _ := newApp(t)
	run(t, a, "project create /p Project")
	// The value is stored later, so it first enters the file in escaped form.
	value := `pa"ss\word-123`
	has(t, run(t, a, `project update /p --now 'key pa"ss\word-123'`), value)
	has(t, run(t, a, `vault set k -d d 'pa"ss\word-123'`), "WARNING", "/p/project.json")
	fail(t, a, `project task add /p 'use pa"ss\word-123'`, "vault:k")
	run(t, a, "project update /p --now 'key vault:k'")
	id := regexp.MustCompile(`#(\d+)`).FindStringSubmatch(run(t, a, "history /p"))
	out := run(t, a, "history show "+id[1])
	has(t, out, "[redacted vault:k]")
	lacks(t, out, "word-123")

	// And a value already in history when it is stored is scrubbed.
	run(t, a, `project update /p --now 'x qu"oted-value'; project update /p --now y; vault set q -d d 'qu"oted-value'`)
	id = regexp.MustCompile(`#(\d+)`).FindStringSubmatch(run(t, a, "history /p"))
	has(t, run(t, a, "history show "+id[1]), "[redacted vault:q]")
}

func TestProjectSimultaneousChanges(t *testing.T) {
	a, _ := newApp(t)
	run(t, a, "project create /p Project")
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if _, err := a.Exec(context.Background(), fmt.Sprintf("project task add /p t%d", i), "t", true); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	out := run(t, a, "project task list /p")
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		seen[strings.Fields(line)[0]] = true
	}
	if len(seen) != 20 {
		t.Fatalf("%d distinct tasks:\n%s", len(seen), out)
	}
}
