package backup

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/CaioSilveira63/persona/internal/store"
)

// A backup is magic, the length of the header, the header, and an age file
// holding a tar: the manifest, the vault, the database, then the files.
const (
	magic     = "PERSONA BACKUP 1\n"
	oldMagic  = "SQLite format 3\x00" // backups were plain databases until 2026-12
	maxHeader = 64 << 10

	manifestName = "manifest.json"
	vaultName    = "vault.json"
	databaseName = "database.db.gz"
	filesDir     = "files/"
)

var errNotBackup = errors.New("this file is not a Persona backup")

// header is all that can be read without the password.
type header struct {
	Created time.Time `json:"created"`
	Key     []byte    `json:"key"` // the private key, encrypted with the password
}

// Manifest says what a backup holds.
type Manifest struct {
	Created time.Time   `json:"created"`
	Parts   store.Parts `json:"parts"`
	Notes   int         `json:"notes"`
	Files   int         `json:"files"`
	Entries int         `json:"entries"` // in the vault
	Bytes   int64       `json:"bytes"`   // of the files
	Old     bool        `json:"old,omitempty"`
}

func writeHeader(w io.Writer, h header) error {
	data, err := json.Marshal(h)
	if err != nil {
		return err
	}
	out := binary.BigEndian.AppendUint32([]byte(magic), uint32(len(data)))
	_, err = w.Write(append(out, data...))
	return err
}

// readHeader leaves r at the encrypted part. old is true for a plain database.
func readHeader(r io.Reader) (h header, old bool, err error) {
	start := make([]byte, len(oldMagic))
	if _, err := io.ReadFull(r, start); err != nil {
		return h, false, errNotBackup
	}
	if string(start) == oldMagic {
		return h, true, nil
	}
	rest := make([]byte, len(magic)-len(start)+4)
	if _, err := io.ReadFull(r, rest); err != nil || string(start)+string(rest[:len(rest)-4]) != magic {
		return h, false, errNotBackup
	}
	size := binary.BigEndian.Uint32(rest[len(rest)-4:])
	if size > maxHeader {
		return h, false, errNotBackup
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(r, data); err != nil || json.Unmarshal(data, &h) != nil {
		return h, false, errNotBackup
	}
	return h, false, nil
}
