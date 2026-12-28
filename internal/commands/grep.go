package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"regexp/syntax"
	"strings"
	"unicode/utf8"

	"github.com/CaioSilveira63/persona/internal/vpath"
)

const (
	maxMatches = 500
	maxLine    = 240
	// maxProgram bounds the compiled pattern, whose size multiplies the work
	// per byte.
	maxProgram = 1000
)

// compile refuses patterns too expensive to run over the tree.
func compile(pattern string) (*regexp.Regexp, error) {
	parsed, err := syntax.Parse(pattern, syntax.Perl)
	if err == nil {
		var program *syntax.Prog
		if program, err = syntax.Compile(parsed.Simplify()); err == nil && len(program.Inst) > maxProgram {
			return nil, errors.New("pattern too complex; simplify it or use -F")
		}
	}
	if err != nil {
		return nil, fmt.Errorf("bad pattern (RE2 syntax, or use -F for plain text): %v", err)
	}
	return regexp.Compile(pattern)
}

type grepper struct {
	ctx                         context.Context
	re                          *regexp.Regexp
	number, list, count, invert bool
	out                         strings.Builder
	matches                     int
}

// excerpt shortens a long line around the match.
func (g *grepper) excerpt(l string) string {
	if len(l) <= maxLine {
		return l
	}
	start := 0
	if loc := g.re.FindStringIndex(l); loc != nil {
		start = max(0, loc[0]-80)
	}
	end := min(len(l), start+maxLine)
	return "…" + strings.ToValidUTF8(l[start:end], "") + "…"
}

func (g *grepper) scan(name, content string) {
	n := 0
	for i, l := range lines(content) {
		if g.ctx.Err() != nil {
			return
		}
		if g.re.MatchString(l) == g.invert {
			continue
		}
		n++
		if g.list || g.count || g.matches >= maxMatches {
			continue
		}
		g.matches++
		prefix := ""
		if name != "" {
			prefix = name + ":"
		}
		if g.number {
			prefix += fmt.Sprintf("%d:", i+1)
		}
		g.out.WriteString(prefix + g.excerpt(l) + "\n")
	}
	switch {
	case g.list && n > 0 && name != "":
		g.out.WriteString(name + "\n")
	case g.count:
		if name != "" {
			g.out.WriteString(name + ":")
		}
		fmt.Fprintf(&g.out, "%d\n", n)
	}
}

func grep(s *session, args []string, input *string) (string, error) {
	f, err := parseFlags(args, "i n l c v F E r R", "e")
	if err != nil {
		return "", err
	}
	pattern, ok := f.values["e"]
	rest := f.args
	if !ok {
		if len(rest) == 0 {
			return "", errors.New("usage: grep [options] pattern [path...]")
		}
		pattern, rest = rest[0], rest[1:]
	}
	if len(pattern) > 500 {
		return "", errors.New("pattern too long")
	}
	literal := ""
	if f.bools["F"] {
		literal, pattern = pattern, regexp.QuoteMeta(pattern)
	} else if regexp.QuoteMeta(pattern) == pattern {
		literal = pattern
	}
	if f.bools["i"] {
		pattern = "(?i)" + pattern
	}
	re, err := compile(pattern)
	if err != nil {
		return "", err
	}
	g := &grepper{ctx: s.ctx, re: re, number: f.bools["n"], list: f.bools["l"], count: f.bools["c"], invert: f.bools["v"]}
	if len(rest) == 0 {
		if input != nil {
			g.scan("", *input)
			return g.out.String(), nil
		}
		rest = []string{"/"}
	}
	// The index only narrows which files can match.
	if g.invert || g.count || !utf8.ValidString(literal) {
		literal = ""
	}
	err = s.tx(func(tx *sql.Tx) error {
		for _, arg := range rest {
			if err := s.grepPath(tx, g, arg, literal, len(rest) > 1); err != nil {
				return err
			}
		}
		return nil
	})
	out := g.out.String()
	if g.matches >= maxMatches {
		out += fmt.Sprintf("… stopped at %d matches; narrow the pattern or path, or use -l.\n", maxMatches)
	}
	return out, err
}

func (s *session) grepPath(tx *sql.Tx, g *grepper, arg, literal string, many bool) error {
	path, err := cleanArg(arg)
	if err != nil {
		return err
	}
	n, err := s.Store.Get(s.ctx, tx, path)
	if err != nil {
		return err
	}
	if !n.Dir {
		name := ""
		if many || g.list {
			name = vpath.Show(path)
		}
		g.scan(name, n.Content)
		return nil
	}
	files, indexed, err := s.Store.Candidates(s.ctx, tx, path, literal)
	if err != nil {
		return err
	}
	if !indexed {
		nodes, err := s.Store.Walk(s.ctx, tx, path)
		if err != nil {
			return err
		}
		for _, k := range nodes {
			if !k.Dir {
				files = append(files, k.Path)
			}
		}
	}
	for _, p := range files {
		if err := s.ctx.Err(); err != nil {
			return err
		}
		file, err := s.Store.Get(s.ctx, tx, p)
		if err != nil {
			return err
		}
		g.scan(vpath.Show(p), file.Content)
		if g.out.Len() > maxPipe {
			return errors.New("too many results; narrow the pattern")
		}
	}
	return nil
}
