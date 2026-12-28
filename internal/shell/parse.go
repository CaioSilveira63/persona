// Package shell turns a command line into plain argument lists. It only parses:
// nothing is ever expanded or executed on the host.
package shell

import (
	"errors"
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

const (
	// MaxCommand bounds the command line, heredocs included.
	MaxCommand = 64 << 10
	maxList    = 20
	maxStages  = 6
)

// Stage is one command of a pipeline.
type Stage struct {
	Args  []string
	Stdin *string // from a heredoc
}

// Pipeline is commands joined by "|".
type Pipeline []Stage

var errUnsupported = errors.New("unsupported shell syntax: only commands, quotes, pipes (|), ';', '&&' and <<'EOF' heredocs work; there are no variables, globs, redirects or substitutions (single-quote text containing $ or *)")

// Parse splits src into pipelines that run in order, stopping at the first error.
func Parse(src string) (out []Pipeline, err error) {
	if len(src) > MaxCommand {
		return nil, fmt.Errorf("command too long (max %d KB)", MaxCommand>>10)
	}
	// Deeply nested input must not take the server down.
	if strings.Count(src, "(")+strings.Count(src, "{") > 2000 {
		return nil, errUnsupported
	}
	defer func() {
		if recover() != nil {
			out, err = nil, errUnsupported
		}
	}()
	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(src), "")
	if err != nil {
		var pe syntax.ParseError
		if errors.As(err, &pe) {
			return nil, fmt.Errorf("syntax error: %s", pe.Text)
		}
		return nil, errUnsupported
	}
	for _, st := range file.Stmts {
		if err := flattenList(st, &out); err != nil {
			return nil, err
		}
	}
	if len(out) == 0 {
		return nil, errors.New("empty command; try help")
	}
	if len(out) > maxList {
		return nil, fmt.Errorf("too many commands (max %d)", maxList)
	}
	return out, nil
}

func flattenList(st *syntax.Stmt, out *[]Pipeline) error {
	if b, ok := st.Cmd.(*syntax.BinaryCmd); ok && b.Op == syntax.AndStmt {
		if err := checkStmt(st); err != nil || len(st.Redirs) > 0 {
			return errUnsupported
		}
		if len(*out) > maxList {
			return errUnsupported
		}
		if err := flattenList(b.X, out); err != nil {
			return err
		}
		return flattenList(b.Y, out)
	}
	var p Pipeline
	if err := flattenPipe(st, &p); err != nil {
		return err
	}
	*out = append(*out, p)
	return nil
}

func checkStmt(st *syntax.Stmt) error {
	if st.Negated || st.Background || st.Coprocess {
		return errUnsupported
	}
	return nil
}

func flattenPipe(st *syntax.Stmt, p *Pipeline) error {
	if err := checkStmt(st); err != nil {
		return err
	}
	switch c := st.Cmd.(type) {
	case *syntax.BinaryCmd:
		if c.Op != syntax.Pipe || len(st.Redirs) > 0 {
			return errUnsupported
		}
		if err := flattenPipe(c.X, p); err != nil {
			return err
		}
		return flattenPipe(c.Y, p)
	case *syntax.CallExpr:
		if len(c.Assigns) > 0 || len(c.Args) == 0 {
			return errUnsupported
		}
		var s Stage
		for _, w := range c.Args {
			a, err := literal(w)
			if err != nil {
				return err
			}
			s.Args = append(s.Args, a)
		}
		for _, r := range st.Redirs {
			if (r.Op != syntax.Hdoc && r.Op != syntax.DashHdoc) || r.N != nil || r.Hdoc == nil || s.Stdin != nil {
				return errUnsupported
			}
			body, err := heredoc(r)
			if err != nil {
				return err
			}
			s.Stdin = &body
		}
		*p = append(*p, s)
		if len(*p) > maxStages {
			return fmt.Errorf("pipeline too long (max %d)", maxStages)
		}
		return nil
	}
	return errUnsupported
}
