// Package links keeps markdown links between files valid when paths change.
// Only absolute links, such as [text](/project/note.md), are handled.
package links

import (
	"net/url"
	"regexp"
	"strings"
)

var target = regexp.MustCompile(`\]\((<?)(/[^)\n>]*?)(>?)(#[^)\n>]*)?(>?)\)`)

// Rewrite points every link at from, or below it, to to. Both paths are
// normalized (no leading slash).
func Rewrite(content, from, to string) string {
	return target.ReplaceAllStringFunc(content, func(match string) string {
		m := target.FindStringSubmatch(match)
		path, err := url.PathUnescape(m[2][1:])
		if err != nil {
			return match
		}
		rest, ok := strings.CutPrefix(path, from)
		if !ok || (rest != "" && rest[0] != '/') {
			return match
		}
		return "](" + m[1] + "/" + Escape(to+rest) + m[3] + m[4] + m[5] + ")"
	})
}

// Escape encodes a path so it can be used as a markdown link destination.
func Escape(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		parts[i] = strings.NewReplacer("(", "%28", ")", "%29").Replace(url.PathEscape(p))
	}
	return strings.Join(parts, "/")
}
