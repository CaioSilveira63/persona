package commands

import (
	"cmp"
	"slices"

	"github.com/CaioSilveira63/persona/internal/store"
)

// sortTree puts what is inside a folder right after it.
func sortTree(nodes []store.Node) {
	slices.SortFunc(nodes, func(a, b store.Node) int { return comparePaths(a.Path, b.Path) })
}

// comparePaths orders by path segment: a slash comes before any other byte.
func comparePaths(a, b string) int {
	for i := range min(len(a), len(b)) {
		switch {
		case a[i] == b[i]:
		case a[i] == '/':
			return -1
		case b[i] == '/':
			return 1
		default:
			return cmp.Compare(a[i], b[i])
		}
	}
	return cmp.Compare(len(a), len(b))
}
