package shell

import (
	"errors"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func literal(w *syntax.Word) (string, error) {
	// Without this, "mkdir x/{a,b}" would create a folder named "{a,b}".
	if syntax.SplitBraces(w) {
		return "", errors.New("brace expansion is not supported: list each path, or quote the text")
	}
	var b strings.Builder
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			if err := unquoted(&b, p.Value); err != nil {
				return "", err
			}
		case *syntax.SglQuoted:
			if p.Dollar {
				return "", errUnsupported
			}
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			if p.Dollar {
				return "", errUnsupported
			}
			for _, q := range p.Parts {
				lit, ok := q.(*syntax.Lit)
				if !ok {
					return "", errUnsupported
				}
				unescape(&b, lit.Value, "\"\\$`")
			}
		default:
			return "", errUnsupported
		}
	}
	return b.String(), nil
}

// unquoted resolves backslashes and refuses globs.
func unquoted(b *strings.Builder, s string) error {
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '\\':
			if i+1 < len(s) {
				i++
				if s[i] != '\n' {
					b.WriteByte(s[i])
				}
			}
		case '*', '?':
			return errors.New("globs are not supported: use find -name '*.md', or quote the text")
		default:
			b.WriteByte(c)
		}
	}
	return nil
}

func unescape(b *strings.Builder, s, special string) {
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			if s[i+1] == '\n' {
				i++
				continue
			}
			if strings.IndexByte(special, s[i+1]) >= 0 {
				i++
			}
		}
		b.WriteByte(s[i])
	}
}

// heredoc returns the body. An unquoted delimiter must not need expansion.
func heredoc(r *syntax.Redirect) (string, error) {
	quoted := false
	for _, p := range r.Word.Parts {
		switch x := p.(type) {
		case *syntax.SglQuoted, *syntax.DblQuoted:
			quoted = true
		case *syntax.Lit:
			quoted = quoted || strings.Contains(x.Value, `\`)
		}
	}
	var b strings.Builder
	for _, p := range r.Hdoc.Parts {
		lit, ok := p.(*syntax.Lit)
		if !ok {
			return "", errors.New("quote the heredoc delimiter (<<'EOF') to keep $ and backticks as text")
		}
		if quoted {
			b.WriteString(lit.Value)
		} else {
			unescape(&b, lit.Value, "\\$`")
		}
	}
	body := b.String()
	if r.Op == syntax.DashHdoc {
		lines := strings.Split(body, "\n")
		for i := range lines {
			lines[i] = strings.TrimLeft(lines[i], "\t")
		}
		body = strings.Join(lines, "\n")
	}
	return body, nil
}
