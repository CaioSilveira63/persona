package bucket

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	unfinished = ".tmp"
	staleAfter = 24 * time.Hour
)

var hashName = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Folder is the built-in bucket: dir/ab/ab12….
type Folder struct {
	dir string
	mu  sync.Mutex // between renewing a file and deleting it
}

// NewFolder uses dir, which is created with the first file.
func NewFolder(dir string) *Folder { return &Folder{dir: dir} }

// Name identifies the built-in bucket.
func (f *Folder) Name() string { return "local" }

func (f *Folder) file(hash string) (string, error) {
	if !hashName.MatchString(hash) {
		return "", errors.New("bad file hash")
	}
	return filepath.Join(f.dir, hash[:2], hash), nil
}

// Save writes beside the target and moves it there once it is on disk.
func (f *Folder) Save(ctx context.Context, r io.Reader, limit int64) (string, int64, error) {
	if err := os.MkdirAll(f.dir, 0o700); err != nil {
		return "", 0, err
	}
	room, err := Room(f.dir)
	if err != nil {
		return "", 0, err
	}
	tmp, err := os.CreateTemp(f.dir, "*"+unfinished)
	if err != nil {
		return "", 0, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	sum := sha256.New()
	size, err := io.Copy(io.MultiWriter(tmp, sum), io.LimitReader(r, min(limit, room)+1))
	switch {
	case err != nil:
		return "", 0, err
	case size > limit:
		return "", 0, ErrTooBig
	case size > room:
		return "", 0, ErrNoRoom
	case ctx.Err() != nil:
		return "", 0, ctx.Err()
	}
	if err := errors.Join(tmp.Sync(), tmp.Close()); err != nil {
		return "", 0, err
	}
	hash := hex.EncodeToString(sum.Sum(nil))
	target, err := f.file(hash)
	if err != nil {
		return "", 0, err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return "", 0, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return hash, size, os.Rename(tmp.Name(), target)
}

// Open returns the stored bytes.
func (f *Folder) Open(_ context.Context, hash string) (io.ReadSeekCloser, error) {
	name, err := f.file(hash)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("the content of this file is missing from the server")
	}
	return file, err
}

// Delete removes bytes last saved before the given time.
func (f *Folder) Delete(_ context.Context, hash string, before time.Time) error {
	name, err := f.file(hash)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	info, err := os.Stat(name)
	if errors.Is(err, os.ErrNotExist) || err == nil && !info.ModTime().Before(before) {
		return nil
	}
	return errors.Join(err, os.Remove(name))
}

// List visits everything stored, and drops what a crash left unfinished.
func (f *Folder) List(ctx context.Context, fn func(hash string) error) error {
	err := filepath.WalkDir(f.dir, func(path string, d os.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case ctx.Err() != nil:
			return ctx.Err()
		case d.IsDir():
			return nil
		case strings.HasSuffix(path, unfinished):
			if info, err := d.Info(); err == nil && time.Since(info.ModTime()) > staleAfter {
				return os.Remove(path)
			}
		case hashName.MatchString(d.Name()):
			return fn(d.Name())
		}
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
