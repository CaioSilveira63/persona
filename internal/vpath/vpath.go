// Package vpath validates and normalizes paths of the virtual tree.
// A normalized path has no leading slash; the root is "".
package vpath

import (
	"errors"
	"path"
	"strings"
	"unicode"
)

const (
	maxPath    = 512
	maxSegment = 128
	maxDepth   = 16
)

// Clean normalizes p. ".." can never climb above the root.
func Clean(p string) (string, error) {
	if len(p) > maxPath {
		return "", errors.New("path too long")
	}
	for _, r := range p {
		if unicode.IsControl(r) || r == '\\' || r == unicode.ReplacementChar {
			return "", errors.New("path has an invalid character")
		}
	}
	c := strings.TrimPrefix(path.Clean("/"+p), "/")
	if c == "" {
		return "", nil
	}
	parts := strings.Split(c, "/")
	if len(parts) > maxDepth {
		return "", errors.New("path too deep")
	}
	for _, s := range parts {
		if len(s) > maxSegment {
			return "", errors.New("path segment too long")
		}
		if strings.TrimSpace(s) != s {
			return "", errors.New("path segments cannot start or end with spaces")
		}
	}
	return c, nil
}

// Parent returns the folder holding p ("" for first-level entries).
func Parent(p string) string {
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return p[:i]
	}
	return ""
}

// Base returns the last segment of p.
func Base(p string) string { return p[strings.LastIndexByte(p, '/')+1:] }

// Join appends name to dir.
func Join(dir, name string) string {
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

// Show renders p as the user sees it.
func Show(p string) string { return "/" + p }

// ProjectFile makes its folder a project.
const ProjectFile = "project.json"

// IsProject reports whether p is the path of a project file.
func IsProject(p string) bool { return Base(p) == ProjectFile }

// IsStored reports whether p may name a file that is neither a note nor a
// project file: any name but theirs.
func IsStored(p string) bool { return !strings.HasSuffix(p, ".md") && !IsProject(p) }

// IsFileName reports whether p can hold text: markdown or a project file.
func IsFileName(p string) bool {
	return IsProject(p) || strings.HasSuffix(p, ".md") && len(Base(p)) > 3
}
