package commands

import (
	"database/sql"

	"github.com/CaioSilveira63/persona/internal/links"
	"github.com/CaioSilveira63/persona/internal/project"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

// relink updates links to a moved path. A file that can no longer be saved is
// reported and left as it was, so it never blocks the move.
func (s *session) relink(tx *sql.Tx, from, to string) (updated int, skipped []string, err error) {
	nodes, err := s.Store.Walk(s.ctx, tx, "")
	if err != nil {
		return 0, nil, err
	}
	for _, n := range nodes {
		if n.Dir {
			continue
		}
		full, err := s.Store.Get(s.ctx, tx, n.Path)
		if err != nil {
			return updated, skipped, err
		}
		content := rewriteLinks(n.Path, full.Content, from, to)
		if content == full.Content {
			continue
		}
		if _, err := s.Store.Put(s.ctx, tx, n.Path, content, s.conn, "link"); err != nil {
			skipped = append(skipped, "/"+n.Path)
			continue
		}
		updated++
	}
	return updated, skipped, nil
}

// rewriteLinks works on the decoded texts of a project file, as its raw JSON
// escapes characters a link may contain.
func rewriteLinks(path, content, from, to string) string {
	rewrite := func(text string) string { return links.Rewrite(text, from, to) }
	if !vpath.IsProject(path) {
		return rewrite(content)
	}
	p, err := project.Parse(content)
	if err != nil {
		return content
	}
	p.MapTexts(rewrite)
	out, err := p.Encode()
	if err != nil {
		return content
	}
	return out
}
