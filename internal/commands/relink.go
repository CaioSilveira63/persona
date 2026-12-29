package commands

import (
	"database/sql"

	"github.com/CaioSilveira63/persona/internal/links"
	"github.com/CaioSilveira63/persona/internal/project"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

// relink updates links to a moved path. A file that can no longer be saved is
// reported and left as it was, so it never blocks the move.
func (s *session) relink(tx *sql.Tx, from, to string) (updated int, skipped []string, err error) {
	var changed []store.Node
	err = s.Store.Files(s.ctx, tx, "", func(n store.Node) error {
		if content := rewriteLinks(n.Path, n.Content, from, to); content != n.Content {
			n.Content = content
			changed = append(changed, n)
		}
		return nil
	})
	if err != nil {
		return 0, nil, err
	}
	for _, n := range changed {
		if _, err := s.Store.Put(s.ctx, tx, n.Path, n.Content, s.conn, "link"); err != nil {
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
