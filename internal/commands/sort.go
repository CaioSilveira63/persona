package commands

import (
	"slices"
	"strings"

	"github.com/CaioSilveira63/persona/internal/store"
)

func sortTree(nodes []store.Node) {
	slices.SortFunc(nodes, func(a, b store.Node) int {
		return slices.Compare(strings.Split(a.Path, "/"), strings.Split(b.Path, "/"))
	})
}
