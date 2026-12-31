package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/CaioSilveira63/persona/internal/commands"
)

type commandArgs struct {
	Command string `json:"command"`
}

type writeArgs struct {
	Path    string  `json:"path"`
	Content *string `json:"content"`
	Version int64   `json:"version"`
}

type editArgs struct {
	Path    string  `json:"path"`
	Old     string  `json:"old"`
	New     *string `json:"new"`
	All     bool    `json:"all"`
	Version int64   `json:"version"`
}

// A missing field must not be read as empty text: it would blank a file or
// delete the matched text.
var (
	errNoContent = errors.New("bad arguments: content is required")
	errNoNew     = errors.New("bad arguments: new is required (empty text deletes)")
)

const instructions = "Persona holds the user's context, shared by all their agents, as a tree of markdown files, with images and other files beside them. Start with read `ls /`, which lists the root and returns its guide. Search before writing; update instead of duplicating."

func object(required []string, props map[string]any) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

func prop(kind, description string) map[string]any {
	return map[string]any{"type": kind, "description": description}
}

var toolList = []map[string]any{
	{
		"name": "read",
		"description": "Read the user's context (their memory across AI providers) with shell-like commands; never changes anything. " +
			"ls, tree, cat (shows images too), grep, find, head, tail, pipes; history [path|show <id>]; project (what is under way: list, show); " +
			"vault list; vault link <name> (URL where the user sees the value); " +
			"vault get <name> (puts the secret in the chat: only to use it); help [command]. " +
			"Paths start at /; no cd, globs or variables. " +
			"Example: grep -ri wine /personal | head",
		"inputSchema": object([]string{"command"}, map[string]any{"command": prop("string", "Command line, e.g. cat /personal/index.md")}),
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "run",
		"description": "Change the tree or vault: mkdir [-p], mv (updates absolute links), rm [-r], restore <id> (ids from history); " +
			"vault set <name> -d '<description>' '<value>' | rm <name> (both final); project (create and update projects, tasks, decisions: help project). Also accepts the read commands.",
		"inputSchema": object([]string{"command"}, map[string]any{"command": prop("string", "Command line, e.g. mv /personal/a.md /personal/b.md")}),
		"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true, "openWorldHint": false},
	},
	{
		"name": "write",
		"description": "Create or overwrite a markdown file; parent folders are created. " +
			"Link files as [title](/folder/note.md), images as ![what it shows](/folder/photo.png) and secrets as vault:<name>. " +
			"To overwrite, pass the version shown when you read it ([/path vN]).",
		"inputSchema": object([]string{"path", "content"}, map[string]any{
			"path": prop("string", "e.g. /personal/wines.md"), "content": prop("string", "Full file content"),
			"version": prop("integer", "Required to overwrite"),
		}),
		"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true, "openWorldHint": false},
	},
	{
		"name":        "edit",
		"description": "Replace exact text in a markdown file. Read it first.",
		"inputSchema": object([]string{"path", "old", "new"}, map[string]any{
			"path": prop("string", "File path"), "old": prop("string", "Exact text to replace, unique unless all"),
			"new": prop("string", "Replacement"), "all": prop("boolean", "Replace every occurrence"),
			"version": prop("integer", "Refuse if the file is no longer at this version"),
		}),
		"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true, "openWorldHint": false},
	},
}

// toolsReply never changes, so it is encoded once.
var toolsReply = func() json.RawMessage {
	b, err := json.Marshal(map[string]any{"tools": toolList})
	if err != nil {
		panic(err) // the list is above
	}
	return b
}()

var errUnknownTool = errors.New("unknown tool")

func decodeArgs(raw json.RawMessage, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errors.New("bad arguments: " + strings.TrimPrefix(err.Error(), "json: "))
	}
	return nil
}

// callTool runs one of the four tools and renders its text. Reading an image also
// returns it.
func (s *Server) callTool(ctx context.Context, name string, raw json.RawMessage, conn string) (string, *commands.Image, error) {
	switch name {
	case "read", "run":
		var a commandArgs
		if err := decodeArgs(raw, &a); err != nil {
			return "", nil, err
		}
		res, err := s.app.Exec(ctx, a.Command, conn, name == "run")
		return render(res, err), res.Image, err
	case "write":
		var a writeArgs
		if err := decodeArgs(raw, &a); err != nil {
			return "", nil, err
		}
		if a.Content == nil {
			return "", nil, errNoContent
		}
		out, err := s.app.Write(ctx, a.Path, *a.Content, a.Version, conn)
		return render(commands.Result{Output: out}, err), nil, err
	case "edit":
		var a editArgs
		if err := decodeArgs(raw, &a); err != nil {
			return "", nil, err
		}
		if a.New == nil {
			return "", nil, errNoNew
		}
		out, err := s.app.Edit(ctx, a.Path, a.Old, *a.New, a.All, a.Version, conn)
		return render(commands.Result{Output: out}, err), nil, err
	}
	return "", nil, errUnknownTool
}

// render joins output, notes and the error of a partly successful line.
func render(res commands.Result, err error) string {
	parts := []string{}
	for _, p := range []string{res.Output, res.Notes} {
		if p = strings.TrimRight(p, "\n"); p != "" {
			parts = append(parts, p)
		}
	}
	if err != nil {
		parts = append(parts, "error: "+err.Error())
	}
	if len(parts) == 0 {
		return "(no output)"
	}
	return strings.Join(parts, "\n")
}
