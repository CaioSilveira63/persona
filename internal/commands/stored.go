package commands

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/CaioSilveira63/persona/internal/links"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vpath"
)

const (
	// maxShown is the largest image handed to an agent.
	maxShown = 5 << 20
	// unusedFor protects bytes saved a moment ago, whose record is not in yet.
	unusedFor = time.Hour
)

var imageTypes = []string{"image/png", "image/jpeg", "image/webp", "image/gif"}

// IsImage reports whether a type is one of the images Persona shows.
func IsImage(kind string) bool { return slices.Contains(imageTypes, kind) }

// Image is a picture an agent sees, in base64.
type Image struct{ Type, Data string }

// PutFile stores a file that is not a note. As with notes, replacing one needs
// its current version.
func (a *App) PutFile(ctx context.Context, path string, r io.Reader, version int64, conn string) (rev int64, err error) {
	path, err = vpath.Clean(path)
	if err != nil {
		return 0, err
	}
	var limits store.Limits
	// Everything that can be refused is, before the bytes are written.
	err = a.Store.Tx(ctx, func(tx *sql.Tx) error {
		if limits, err = a.Store.Limits(ctx, tx); err != nil {
			return err
		}
		return a.replaceable(ctx, tx, path, version)
	})
	if err != nil {
		return 0, err
	}
	a.bytes.RLock() // no cleanup between the bytes and their record
	defer a.bytes.RUnlock()
	head := make([]byte, 512)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return 0, err
	}
	head = head[:n]
	kind, _, _ := strings.Cut(http.DetectContentType(head), ";")
	hash, size, err := a.Bucket.Save(ctx, io.MultiReader(bytes.NewReader(head), r), limits.File)
	if err != nil {
		return 0, err
	}
	blob := store.Blob{Hash: hash, Size: size, Type: kind, Bucket: a.Bucket.Name()}
	err = a.Store.Tx(ctx, func(tx *sql.Tx) error {
		if err := a.replaceable(ctx, tx, path, version); err != nil {
			return err
		}
		if _, err := a.Store.Blob(ctx, tx, hash); errors.Is(err, store.ErrNotFound) {
			used, err := a.Store.BlobSpace(ctx, tx)
			if err != nil {
				return err
			}
			if used+size > limits.Total {
				return errors.New("no space left for files: raise the limit in Settings. Deleted files count for 90 days, while they can be restored")
			}
		} else if err != nil {
			return err
		}
		rev, err = a.Store.PutBlob(ctx, tx, path, blob, conn, "write")
		return err
	})
	return rev, err
}

func (a *App) replaceable(ctx context.Context, tx *sql.Tx, path string, version int64) error {
	if !vpath.IsStored(path) {
		return fmt.Errorf("%s: notes are saved as text, with write", vpath.Show(path))
	}
	n, err := a.Store.Stat(ctx, tx, path)
	switch {
	case errors.Is(err, store.ErrNotFound):
		if version != 0 {
			return fmt.Errorf("%s no longer exists; see history", vpath.Show(path))
		}
		return nil
	case err != nil:
		return err
	case n.Dir:
		return fmt.Errorf("%s is a folder", vpath.Show(path))
	case version == 0:
		return fmt.Errorf("%s already exists (v%d): replacing it needs that version", vpath.Show(path), n.Rev)
	case version != n.Rev:
		return staleError(path, n.Rev)
	}
	return nil
}

// OpenFile returns the bytes of a stored file, or of a kept version of one when
// version is set.
func (a *App) OpenFile(ctx context.Context, path string, version int64) (name string, b store.Blob, body io.ReadSeekCloser, err error) {
	err = a.Store.Tx(ctx, func(tx *sql.Tx) error {
		var hash string
		if version != 0 {
			v, err := a.Store.Version(ctx, tx, version)
			if err != nil {
				return err
			}
			name, hash = v.Path, v.Hash
		} else {
			if name, err = vpath.Clean(path); err != nil {
				return err
			}
			n, err := a.Store.Stat(ctx, tx, name)
			if err != nil {
				return err
			}
			hash = n.Hash
		}
		if hash == "" {
			return fmt.Errorf("%s is not a stored file", vpath.Show(name))
		}
		b, err = a.Store.Blob(ctx, tx, hash)
		return err
	})
	if err == nil {
		body, err = a.Bucket.Open(ctx, b.Hash)
	}
	return vpath.Base(name), b, body, err
}

// Reading keeps stored bytes from being cleaned up until done is called.
func (a *App) Reading() (done func()) {
	a.bytes.RLock()
	return a.bytes.RUnlock
}

// CleanUp deletes the bytes nothing uses, every day until ctx ends.
func (a *App) CleanUp(ctx context.Context) {
	tick := time.NewTicker(24 * time.Hour)
	defer tick.Stop()
	for {
		if err := a.cleanUp(ctx); err != nil && ctx.Err() == nil {
			log.Printf("cleaning up files failed: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (a *App) cleanUp(ctx context.Context) error {
	if !a.bytes.TryLock() {
		return nil // in use; the next time will do
	}
	defer a.bytes.Unlock()
	used := map[string]bool{}
	err := a.Store.Tx(ctx, func(tx *sql.Tx) error {
		if err := a.Store.ForgetBlobs(ctx, tx); err != nil {
			return err
		}
		all, err := a.Store.Blobs(ctx, tx)
		for _, b := range all {
			used[b.Hash] = true
		}
		return err
	})
	if err != nil {
		return err
	}
	before := time.Now().Add(-unusedFor)
	return a.Bucket.List(ctx, func(hash string) error {
		if used[hash] {
			return nil
		}
		return a.Bucket.Delete(ctx, hash, before)
	})
}

// describe is what a command prints for a file it cannot print.
func (s *session) describe(tx *sql.Tx, path, hash string) (string, error) {
	b, err := s.Store.Blob(s.ctx, tx, hash)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("[%s: %s, %d bytes; not text. The user opens it at %s/f/%s; a terminal downloads it with: persona get %s]\n",
		vpath.Show(path), b.Type, b.Size, s.BaseURL, links.Escape(path), vpath.Show(path)), nil
}

// look shows an image to the agent. Anything else leaves the call as it was.
func (s *session) look(path string) error {
	p, err := cleanArg(path)
	if err != nil || !vpath.IsStored(p) {
		return err
	}
	_, b, body, err := s.OpenFile(s.ctx, p, 0)
	if err != nil {
		return err
	}
	defer body.Close()
	if !IsImage(b.Type) || b.Size > maxShown {
		return nil
	}
	data, err := io.ReadAll(body)
	if err == nil {
		s.image = &Image{b.Type, base64.StdEncoding.EncodeToString(data)}
	}
	return err
}
