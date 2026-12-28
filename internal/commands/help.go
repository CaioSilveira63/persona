package commands

import (
	"fmt"
	"strings"
)

const projectHelp = `Projects: anything under way. A project is a folder with a project.json.

project list [path]               active projects; --status active|paused|done|all, --dev-location <label>
project show <path>               everything about one project
project create <path> <description>
project update <path>             --description <text>, --now <text> (where it stands), --status active|paused|done

project task          list | show | add | update
project decision      list | add | remove
project repo          add | remove
project dev-location  add | remove

help project task   for details and examples`

// projectTopics is the help of each thing a project holds.
var projectTopics = map[string]string{
	"task": `project task list <path> [--status open|done|dropped|all] [--priority low|normal|high]
project task show <path> <created>
project task add <path> <title> [--description <text>] [--priority low|normal|high]
project task update <path> <created> [--title <text>] [--description <text>] [--priority low|normal|high] [--status open|done|dropped]

Lists open tasks by default; show prints the description. <created> is the date and time shown in the list.

Example: project task add /personal/trip 'Book the hotel' --priority high`,
	"decision": `project decision list <path>
project decision add <path> <text>            a decision the user made, with its reason
project decision remove <path> <created>

<created> is the date and time shown in the list.

Example: project decision add /personal/trip 'Go by train: the airport is too far'`,
	"repo": `project repo add <path> <label> <url>         an existing label is replaced
project repo remove <path> <label>

Example: project repo add /app-x android https://github.com/example/app-x`,
	"dev-location": `project dev-location add <path> <label> [folder]   where it is developed: a machine or cloud workspace; an existing label is replaced
project dev-location remove <path> <label>

Example: project dev-location add /app-x laptop '~/code/app-x'`,
}

const vaultHelp = `vault list                                       names and descriptions
vault get <name>                                 the value, into the chat
vault link <name>                                a URL where the user sees the value
vault set <name> [-d '<description>'] '<value>'  or the value in a <<'EOF' heredoc; a new entry needs -d
vault rm <name>

Files refer to an entry as vault:<name>. set and rm are final.`

func help(_ *session, args []string, _ *string) (string, error) {
	if len(args) == 0 {
		return overview(), nil
	}
	c, ok := registry[args[0]]
	if !ok {
		return "", fmt.Errorf("unknown command %q; supported: %s", clip(args[0], 40), strings.Join(order, " "))
	}
	if args[0] == "project" && len(args) > 1 {
		if topic, ok := projectTopics[args[1]]; ok {
			return topic, nil
		}
	}
	if c.help != "" {
		return c.help, nil
	}
	return c.usage, nil
}

func overview() string {
	var b strings.Builder
	for _, name := range order {
		b.WriteString(registry[name].usage + "\n")
	}
	b.WriteString("Pipes, ';' and '&&' work. No globs, variables or redirects. Paths start at /.\nLink to another file as [title](/project/note.md); mv updates those links.")
	return b.String()
}

// projectUsage is what an error about a project action shows.
func projectUsage(action string) string {
	thing, _, nested := strings.Cut(action, " ")
	text, ok := projectTopics[thing]
	if !ok {
		text = projectHelp
	}
	if nested || !ok {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "project "+action+" ") {
				return "usage: " + line
			}
		}
	}
	return text
}
