// Package webui carries the built web UI (see /web) inside the binary.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Open returns a file of the built site. The build replaces text files by their
// gzip form, which compressed reports. Nothing is found before the UI is built.
func Open(name string) (file fs.File, compressed bool, err error) {
	if file, err = dist.Open("dist/" + name + ".gz"); err == nil {
		return file, true, nil
	}
	file, err = dist.Open("dist/" + name)
	return file, false, err
}
