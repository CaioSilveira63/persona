package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"filippo.io/age"

	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/store"
)

// ErrNoKey is returned until the account has a key.
var ErrNoKey = errors.New("sign in again with your password first: backups are locked with a key made from it")

// Backup is ready to be written out, once. Close it afterwards.
type Backup struct {
	app      *commands.App
	key      store.BackupKey
	dir      string
	manifest Manifest
	vault    []byte
	blobs    []store.Blob
	done     func()
}

// Prepare takes the chosen parts as they are now. Work files go in a folder
// inside dir.
func Prepare(ctx context.Context, app *commands.App, dir string, parts store.Parts) (b *Backup, err error) {
	if parts == (store.Parts{}) {
		return nil, errors.New("choose what the backup should include")
	}
	key, ok, err := app.Store.BackupKey(ctx)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNoKey
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	work, err := os.MkdirTemp(dir, "backup-*")
	if err != nil {
		return nil, err
	}
	b = &Backup{app: app, key: key, dir: work, done: app.Reading()}
	defer func() {
		if err != nil {
			b.Close()
		}
	}()
	db := filepath.Join(work, "p.db")
	taken, err := app.Store.Snapshot(ctx, db, parts)
	if err != nil {
		return nil, err
	}
	b.blobs = taken.Blobs
	b.manifest = Manifest{Created: time.Now().UTC().Truncate(time.Second), Parts: parts,
		Notes: taken.Notes, Files: taken.Files, Entries: len(taken.Secrets)}
	for _, blob := range taken.Blobs {
		b.manifest.Bytes += blob.Size
		// Better to fail now than halfway through a download.
		body, err := app.Bucket.Open(ctx, blob.Hash)
		if err != nil {
			return nil, err
		}
		body.Close()
	}
	plain, err := app.Vault.Reveal(taken.Secrets)
	if err != nil {
		return nil, err
	}
	if b.vault, err = json.Marshal(plain); err != nil {
		return nil, err
	}
	return b, compress(db, b.database())
}

func (b *Backup) database() string { return filepath.Join(b.dir, databaseName) }

// Close removes the work files.
func (b *Backup) Close() error {
	b.done()
	return os.RemoveAll(b.dir)
}

// Name is a good name for the file.
func (b *Backup) Name() string {
	return "persona-" + b.manifest.Created.Format("2006-01-02") + ".personabackup"
}

// Write sends the encrypted file. A file cut short does not open.
func (b *Backup) Write(ctx context.Context, w io.Writer) error {
	lock, err := age.ParseX25519Recipient(b.key.Public)
	if err != nil {
		return err
	}
	if err := writeHeader(w, header{b.manifest.Created, b.key.Private}); err != nil {
		return err
	}
	sealed, err := age.Encrypt(w, lock)
	if err != nil {
		return err
	}
	t := tar.NewWriter(sealed)
	manifest, err := json.Marshal(b.manifest)
	if err != nil {
		return err
	}
	if err := add(t, manifestName, int64(len(manifest)), bytes.NewReader(manifest)); err != nil {
		return err
	}
	if err := add(t, vaultName, int64(len(b.vault)), bytes.NewReader(b.vault)); err != nil {
		return err
	}
	if err := b.addDatabase(t); err != nil {
		return err
	}
	for _, blob := range b.blobs {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := b.addBlob(ctx, t, blob); err != nil {
			return err
		}
	}
	return errors.Join(t.Close(), sealed.Close())
}

func (b *Backup) addDatabase(t *tar.Writer) error {
	f, err := os.Open(b.database())
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	return add(t, databaseName, info.Size(), f)
}

func (b *Backup) addBlob(ctx context.Context, t *tar.Writer, blob store.Blob) error {
	body, err := b.app.Bucket.Open(ctx, blob.Hash)
	if err != nil {
		return err
	}
	defer body.Close()
	return add(t, filesDir+blob.Hash, blob.Size, body)
}

func add(t *tar.Writer, name string, size int64, r io.Reader) error {
	if err := t.WriteHeader(&tar.Header{Name: name, Size: size, Mode: 0o600}); err != nil {
		return err
	}
	_, err := io.Copy(t, r)
	return err
}

func compress(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	z := gzip.NewWriter(out)
	_, err = io.Copy(z, in)
	return errors.Join(err, z.Close(), out.Close(), os.Remove(from))
}
