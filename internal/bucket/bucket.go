// Package bucket keeps the bytes of stored files, apart from the database. The
// built-in bucket is a folder; an external one only has to do the same.
package bucket

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrTooBig is returned by Save for more bytes than allowed.
var ErrTooBig = errors.New("the file is over the size limit")

// ErrNoRoom is returned by Save when the disk is nearly full.
var ErrNoRoom = errors.New("the server's disk is nearly full")

// Bucket stores bytes under their SHA-256, in hex. What is stored never changes.
type Bucket interface {
	// Name is recorded with each file, to know which bucket holds it.
	Name() string
	// Save stores up to limit bytes. Saving what is there already renews its time.
	Save(ctx context.Context, r io.Reader, limit int64) (hash string, size int64, err error)
	Open(ctx context.Context, hash string) (io.ReadSeekCloser, error)
	// Delete removes bytes last saved before the given time.
	Delete(ctx context.Context, hash string, before time.Time) error
	// List visits everything stored.
	List(ctx context.Context, fn func(hash string) error) error
}
