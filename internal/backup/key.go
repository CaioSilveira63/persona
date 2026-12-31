// Package backup turns Persona into one encrypted file and back. It keeps and
// schedules nothing.
package backup

import (
	"bytes"
	"errors"
	"io"
	"runtime/debug"
	"sync"

	"filippo.io/age"

	"github.com/CaioSilveira63/persona/internal/store"
)

// workFactor sets the cost of trying a password: 64 MB of memory each.
const workFactor = 16

// deriving is serialized so parallel tries cannot exhaust memory.
var deriving sync.Mutex

// ErrPassword is returned for a password that does not open a backup.
var ErrPassword = errors.New("wrong password: use the one your account had when this backup was made")

func derive() (done func()) {
	deriving.Lock()
	return func() {
		debug.FreeOSMemory()
		deriving.Unlock()
	}
}

// NewKey makes the pair that protects the backups of an account: the public key
// locks them, and the private one leaves here only encrypted with the password.
func NewKey(password string) (store.BackupKey, error) {
	pair, err := age.GenerateX25519Identity()
	if err != nil {
		return store.BackupKey{}, err
	}
	lock, err := age.NewScryptRecipient(password)
	if err != nil {
		return store.BackupKey{}, err
	}
	lock.SetWorkFactor(workFactor)
	defer derive()()
	var private bytes.Buffer
	w, err := age.Encrypt(&private, lock)
	if err != nil {
		return store.BackupKey{}, err
	}
	if _, err := io.WriteString(w, pair.String()); err != nil {
		return store.BackupKey{}, err
	}
	if err := w.Close(); err != nil {
		return store.BackupKey{}, err
	}
	return store.BackupKey{Public: pair.Recipient().String(), Private: private.Bytes()}, nil
}

func openKey(private []byte, password string) (*age.X25519Identity, error) {
	unlock, err := age.NewScryptIdentity(password)
	if err != nil {
		return nil, ErrPassword // empty
	}
	unlock.SetMaxWorkFactor(workFactor)
	defer derive()()
	r, err := age.Decrypt(bytes.NewReader(private), unlock)
	if err != nil {
		return nil, ErrPassword
	}
	text, err := io.ReadAll(io.LimitReader(r, 1024))
	if err != nil {
		return nil, ErrPassword
	}
	return age.ParseX25519Identity(string(text))
}
