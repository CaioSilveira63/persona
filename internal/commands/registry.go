package commands

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/CaioSilveira63/persona/internal/shell"
)

const (
	// MaxOutput bounds what one call returns.
	MaxOutput = 30000
	maxPipe   = 4 << 20
	timeout   = 5 * time.Second
)

type handler func(s *session, args []string, input *string) (string, error)

// command describes one terminal command. A command with subcommands lists
// which of them change data; otherwise mutates applies to the whole command. A
// subcommand may have two words, such as "task add".
type command struct {
	usage   string
	help    string // detail for "help <command>", when usage is not enough
	mutates bool
	subs    map[string]bool // subcommand -> mutates
	run     handler
}

var registry map[string]command

func init() {
	registry = map[string]command{
		"ls":      {usage: "ls [-l] [-a] [path]", run: ls},
		"tree":    {usage: "tree [-L depth] [-a] [path]", run: tree},
		"cat":     {usage: "cat [-n] file...", run: cat},
		"grep":    {usage: "grep [-i] [-n] [-l] [-c] [-v] [-F] [-e pattern] pattern [path...]  (folders are searched recursively)", run: grep},
		"find":    {usage: "find [path] [-name glob | -iname glob] [-type f|d] [-maxdepth n]", run: find},
		"head":    {usage: "head [-n lines] [file...]", run: head},
		"tail":    {usage: "tail [-n lines] [file...]", run: tail},
		"history": {usage: "history [-n count] [path] | history show <id>", run: history},
		"help":    {usage: "help [command]", run: help},
		"mkdir":   {usage: "mkdir [-p] folder...", mutates: true, run: mkdir},
		"mv":      {usage: "mv source destination", mutates: true, run: mv},
		"rm":      {usage: "rm [-r] [-f] path...", mutates: true, run: rm},
		"restore": {usage: "restore <version id>  (ids from history)", mutates: true, run: restore},
		"vault": {usage: "vault list | vault get <name> | vault link <name> | vault set <name> [-d '<description>'] <value> (or <<'EOF') | vault rm <name>",
			subs: map[string]bool{"list": false, "get": false, "link": false, "set": true, "rm": true}, help: vaultHelp, run: vaultCmd},
		"project": {usage: "project list | show | create | update | task | decision | repo | dev-location  (help project)",
			subs: projectActions, help: projectHelp, run: projectCmd},
	}
}

var order = strings.Fields("ls tree cat grep find head tail history project vault mkdir mv rm restore help")

// Result is the output of a call. Notes (versions, folder rules) are not part of
// the data stream and never enter pipes.
type Result struct {
	Output string
	Notes  string
	Image  *Image // shown to an agent beside the output
}

// Exec runs a command line. Without write access, anything that changes data is refused.
func (a *App) Exec(ctx context.Context, line, conn string, write bool) (Result, error) {
	pipelines, err := shell.Parse(line)
	if err != nil {
		return Result{}, err
	}
	return a.run(ctx, pipelines, conn, write)
}

// ExecArgs runs one already-split command, as the CLI sends it.
func (a *App) ExecArgs(ctx context.Context, args []string, stdin *string, conn string) (Result, error) {
	if len(args) == 0 {
		args = []string{"help"}
	}
	return a.run(ctx, []shell.Pipeline{{{Args: args, Stdin: stdin}}}, conn, true)
}

func (a *App) run(ctx context.Context, pipelines []shell.Pipeline, conn string, write bool) (Result, error) {
	// Refuse the whole line before running any part of it.
	for _, p := range pipelines {
		for i, st := range p {
			c, err := lookup(st.Args, write)
			if err != nil {
				return Result{}, err
			}
			if i > 0 && c.mutates {
				return Result{}, errors.New("commands that change data cannot take a pipe")
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	s := &session{App: a, ctx: ctx, conn: conn, noted: map[string]bool{}}
	var out strings.Builder
	var failure error
	for _, p := range pipelines {
		var input *string
		committed := false
		for _, st := range p {
			in := input
			if st.Stdin != nil {
				in = st.Stdin
			}
			if ctx.Err() != nil {
				break
			}
			committed = false
			res, err := registry[st.Args[0]].run(s, st.Args[1:], in)
			if err != nil {
				failure = fmt.Errorf("%s: %w", st.Args[0], err)
				break
			}
			if len(res) > maxPipe || out.Len() > maxPipe {
				failure = errors.New("output too large; narrow the path or pattern")
				break
			}
			input = &res
			c, _ := lookup(st.Args, true)
			committed = c.mutates
		}
		if ctx.Err() != nil && !committed {
			failure = errors.New("command took too long; narrow it")
		}
		if failure != nil {
			break
		}
		if input != nil && *input != "" {
			out.WriteString(strings.TrimSuffix(*input, "\n") + "\n")
		}
	}
	return Result{Output: Truncate(out.String()), Notes: Truncate(strings.Join(s.notes, "\n")), Image: s.image}, failure
}

func lookup(args []string, write bool) (command, error) {
	if len(args) == 0 {
		return command{}, errors.New("empty command")
	}
	c, ok := registry[args[0]]
	if !ok {
		return c, fmt.Errorf("unknown command %q; supported: %s", clip(args[0], 40), strings.Join(order, " "))
	}
	mutates := c.mutates
	if c.subs != nil {
		if len(args) < 2 {
			return c, fmt.Errorf("usage: %s", c.usage)
		}
		m, ok := c.subs[args[1]]
		if !ok && len(args) > 2 {
			m, ok = c.subs[args[1]+" "+args[2]]
		}
		if !ok && args[0] == "project" {
			return c, fmt.Errorf("incomplete or unknown project command\n%s", projectUsage(args[1]))
		}
		if !ok {
			return c, fmt.Errorf("unknown %s subcommand; usage: %s", args[0], c.usage)
		}
		mutates = m
	}
	if mutates && !write {
		return c, fmt.Errorf("%s changes data: use the run tool (read is read-only)", args[0])
	}
	c.mutates = mutates
	return c, nil
}

// Truncate bounds output at a line boundary and says how to narrow it.
func Truncate(s string) string {
	if len(s) <= MaxOutput {
		return s
	}
	cut := strings.LastIndexByte(s[:MaxOutput], '\n')
	if cut < 0 {
		cut = MaxOutput
	}
	return strings.ToValidUTF8(s[:cut], "") +
		fmt.Sprintf("\n… truncated (%d more lines). Narrow with a deeper path, grep, head/tail or tree -L.\n", strings.Count(s[cut:], "\n"))
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "") + "…"
}
