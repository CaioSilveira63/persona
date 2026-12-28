package store

import (
	"context"
	"strings"
	"unicode/utf8"
)

// Candidates returns the paths under dir whose content may contain literal,
// using the trigram index. It returns ok=false when the index cannot help.
func (s *Store) Candidates(ctx context.Context, tx Querier, dir, literal string) (paths []string, ok bool, err error) {
	if utf8.RuneCountInString(literal) < 3 {
		return nil, false, nil
	}
	lo, hi := below(dir)
	query := `"` + strings.ReplaceAll(literal, `"`, `""`) + `"`
	rows, err := tx.QueryContext(ctx,
		`SELECT path FROM fts WHERE fts MATCH ? AND (path=? OR (path>=? AND path<?)) ORDER BY path`, query, dir, lo, hi)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, false, err
		}
		paths = append(paths, p)
	}
	return paths, true, rows.Err()
}
