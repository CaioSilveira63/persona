package backup

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"filippo.io/age"

	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/store"
	"github.com/CaioSilveira63/persona/internal/vault"
)

const (
	maxManifest = 64 << 10
	maxVault    = 64 << 20
	maxDatabase = 4 << 30
)

// reader goes through an open backup.
type reader struct {
	*tar.Reader
	file     *os.File
	manifest Manifest
}

func (r *reader) Close() error { return r.file.Close() }

// next moves to the entry that must come now.
func (r *reader) next(name string, limit int64) (io.Reader, error) {
	h, err := r.Next()
	if err != nil || h.Name != name || h.Size > limit {
		return nil, errDamaged
	}
	return r, nil
}

var errDamaged = errors.New("the backup is damaged or incomplete")

// contents is the decrypted part of a backup. Whatever stops it from being read
// means the same to a person.
type contents struct{ io.Reader }

func (c contents) Read(b []byte) (int, error) {
	n, err := c.Reader.Read(b)
	if err != nil && err != io.EOF {
		err = errDamaged
	}
	return n, err
}

// open checks the password and reads the manifest. For an old backup, which is a
// plain database, Reader is nil.
func open(file, password string) (*reader, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	r, err := unlock(f, password)
	if err != nil {
		f.Close()
		return nil, err
	}
	return r, nil
}

func unlock(f *os.File, password string) (*reader, error) {
	in := bufio.NewReader(f)
	h, old, err := readHeader(in)
	if err != nil {
		return nil, err
	}
	if old {
		return &reader{file: f, manifest: Manifest{Old: true, Parts: store.Parts{Notes: true, Vault: true}}}, nil
	}
	key, err := openKey(h.Key, password)
	if err != nil {
		return nil, err
	}
	plain, err := age.Decrypt(in, key)
	if err != nil {
		return nil, errDamaged
	}
	r := &reader{Reader: tar.NewReader(contents{plain}), file: f}
	entry, err := r.next(manifestName, maxManifest)
	if err != nil {
		return nil, err
	}
	if err := json.NewDecoder(entry).Decode(&r.manifest); err != nil {
		return nil, errDamaged
	}
	return r, nil
}

// NeedsPassword reports whether file is a backup and whether it is encrypted.
func NeedsPassword(file string) (bool, error) {
	f, err := os.Open(file)
	if err != nil {
		return false, err
	}
	defer f.Close()
	_, old, err := readHeader(f)
	return !old, err
}

// Inspect says what a backup holds.
func Inspect(file, password string) (Manifest, error) {
	r, err := open(file, password)
	if err != nil {
		return Manifest{}, err
	}
	return r.manifest, r.Close()
}

// Restore replaces the chosen parts with those in the backup. Nothing changes
// unless all of it is there. Work files go in a folder inside dir.
func Restore(ctx context.Context, app *commands.App, dir, file, password string, parts store.Parts, conn string) error {
	r, err := open(file, password)
	if err != nil {
		return err
	}
	defer r.Close()
	has := r.manifest.Parts
	if parts == (store.Parts{}) || parts.Notes && !has.Notes || parts.Files && !has.Files || parts.Vault && !has.Vault {
		return errors.New("choose parts that the backup holds")
	}
	work, err := os.MkdirTemp(dir, "restore-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	defer app.Reading()() // the files coming in are not cleaned up meanwhile
	db := filepath.Join(work, "p.db")
	if r.manifest.Old {
		err = copyFile(file, db)
	} else {
		err = r.unpack(ctx, app, db, parts)
	}
	if err != nil {
		return err
	}
	if r.manifest.Old {
		if err := upgrade(ctx, db); err != nil {
			return err
		}
	}
	return app.Store.Merge(ctx, db, parts, conn)
}

// upgrade checks a database and brings it to the current schema.
func upgrade(ctx context.Context, file string) error {
	if err := store.Check(ctx, file); err != nil {
		return err
	}
	db, err := store.Open(file)
	if err != nil {
		return err
	}
	return db.Close()
}

// unpack leaves a database ready to merge, and the files in the bucket.
func (r *reader) unpack(ctx context.Context, app *commands.App, file string, parts store.Parts) error {
	entry, err := r.next(vaultName, maxVault)
	if err != nil {
		return err
	}
	var entries []vault.Plain
	if err := json.NewDecoder(entry).Decode(&entries); err != nil {
		return errDamaged
	}
	if entry, err = r.next(databaseName, maxDatabase); err != nil {
		return err
	}
	z, err := gzip.NewReader(entry)
	if err != nil {
		return errDamaged
	}
	if err := writeFile(file, io.LimitReader(z, maxDatabase)); err != nil {
		return err
	}
	if err := upgrade(ctx, file); err != nil {
		return err
	}
	db, err := store.Open(file)
	if err != nil {
		return err
	}
	err = app.Vault.Fill(ctx, db, entries)
	if err = errors.Join(err, db.Close()); err != nil {
		return err
	}
	// Read to the end even without the files: only then is the backup known whole.
	return r.files(ctx, app, parts.Files)
}

func (r *reader) files(ctx context.Context, app *commands.App, keep bool) error {
	var size int64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return errDamaged
		}
		hash, ok := strings.CutPrefix(h.Name, filesDir)
		if !ok {
			return errDamaged
		}
		size += h.Size
		if !keep {
			continue
		}
		got, _, err := app.Bucket.Save(ctx, r, h.Size)
		if err != nil {
			return err
		}
		if got != hash {
			return errDamaged
		}
	}
	if size != r.manifest.Bytes {
		return errDamaged
	}
	return nil
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	return writeFile(to, in)
}

func writeFile(name string, r io.Reader) error {
	f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	return errors.Join(err, f.Close())
}
