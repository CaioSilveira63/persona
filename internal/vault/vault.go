// Package vault encrypts secrets with a key that lives outside the database.
package vault

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/CaioSilveira63/persona/internal/store"
)

const (
	// Prefix marks a reference to a vault entry inside the tree.
	Prefix   = "vault:"
	maxValue = 16 << 10
	// guardMin is the shortest value the content guard looks for.
	guardMin   = 8
	maxEntries = 500
	// maxDescription bounds the plain text kept beside a value.
	maxDescription = 200
)

var entryName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// Vault is the only code that sees secret values.
type Vault struct {
	db   *store.Store
	aead cipher.AEAD
}

// New builds the vault from a base64 32-byte key and installs the guard that
// keeps stored values out of files.
func New(db *store.Store, key string) (*Vault, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(key))
	if err != nil || len(raw) != 32 {
		return nil, errors.New("vault key must be 32 bytes in base64")
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	v := &Vault{db: db, aead: aead}
	db.Guard, db.Redact = v.guard, v.redact
	return v, nil
}

// Parse accepts "name" or "vault:name".
func Parse(ref string) (string, error) {
	name := strings.TrimPrefix(ref, Prefix)
	if !entryName.MatchString(name) {
		return "", errors.New("a vault entry name has letters, digits, . _ - (no slashes)")
	}
	return name, nil
}

func (v *Vault) open(e store.Secret) (string, error) {
	plain, err := v.aead.Open(nil, e.Nonce, e.Data, []byte(e.Name))
	if err != nil {
		return "", fmt.Errorf("vault:%s cannot be decrypted with the current key", e.Name)
	}
	return string(plain), nil
}

// Unreadable counts the entries the current key does not open.
func (v *Vault) Unreadable(ctx context.Context) (n int, err error) {
	err = v.db.Tx(ctx, func(tx *sql.Tx) error {
		all, err := v.db.Secrets(ctx, tx)
		for _, e := range all {
			if _, err := v.open(e); err != nil {
				n++
			}
		}
		return err
	})
	return n, err
}

// seal encrypts a value, bound to the entry name.
func (v *Vault) seal(name, value string) (nonce, data []byte, err error) {
	nonce = make([]byte, v.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	return nonce, v.aead.Seal(nil, nonce, []byte(value), []byte(name)), nil
}

// Set stores a value. An empty description keeps the one of an existing entry;
// a new entry needs one.
func (v *Vault) Set(ctx context.Context, tx *sql.Tx, name, description, value string) error {
	if value == "" || len(value) > maxValue {
		return fmt.Errorf("value must have 1 to %d bytes", maxValue)
	}
	all, err := v.db.Secrets(ctx, tx)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(e store.Secret) bool { return e.Name == name })
	description = strings.TrimSpace(description)
	switch {
	case description == "" && i >= 0:
		description = all[i].Description
	case description == "":
		return errors.New("a new entry needs a description: vault set <name> -d '<what it is for>' '<value>'")
	}
	if i < 0 && len(all) >= maxEntries {
		return errors.New("the vault is full")
	}
	if len(description) > maxDescription || strings.ContainsAny(description, "\r\n") {
		return fmt.Errorf("the description is one line of up to %d bytes", maxDescription)
	}
	guarded := GuardedValue(value)
	// The description is stored in the clear.
	if guarded != "" && strings.Contains(description, guarded) {
		return errors.New("refused: the description contains the value")
	}
	if err := v.guard(ctx, tx, description); err != nil {
		return err
	}
	// Versions kept before the value was known must lose it too.
	if guarded != "" {
		// History may hold it with values stored earlier already redacted inside.
		partial, err := v.redact(ctx, tx, guarded)
		if err != nil {
			return err
		}
		for _, form := range append(Forms(guarded), Forms(partial)...) {
			if err := v.db.Scrub(ctx, tx, form, "[redacted "+Prefix+name+"]"); err != nil {
				return err
			}
		}
	}
	nonce, data, err := v.seal(name, value)
	if err != nil {
		return err
	}
	return v.db.PutSecret(ctx, tx, store.Secret{Name: name, Description: description, Nonce: nonce, Data: data})
}

// Get returns a value and records who read it.
func (v *Vault) Get(ctx context.Context, name, conn string) (string, error) {
	var value string
	err := v.db.Tx(ctx, func(tx *sql.Tx) error {
		e, err := v.db.GetSecret(ctx, tx, name)
		if err != nil {
			return err
		}
		value, err = v.open(e)
		return err
	})
	if err != nil {
		return "", err
	}
	if err := v.db.Audit(ctx, conn, "vault.get", name); err != nil {
		return "", err
	}
	return value, nil
}

// GuardedValue is the form of a value the tree is checked for, empty when it is
// too short to look for.
func GuardedValue(value string) string {
	if value = strings.TrimSpace(value); len(value) < guardMin {
		return ""
	}
	return value
}

// Forms lists how a value appears in stored files: as it is and, when that
// differs, as project.json escapes it.
func Forms(value string) []string {
	if value == "" {
		return nil
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return []string{value}
	}
	escaped := strings.TrimSuffix(b.String(), "\n")
	if escaped = escaped[1 : len(escaped)-1]; escaped == value {
		return []string{value}
	}
	return []string{value, escaped}
}

// found calls fn for every stored value present in content, in each form.
func (v *Vault) found(ctx context.Context, tx *sql.Tx, content string, fn func(ref, value string) error) error {
	all, err := v.db.Secrets(ctx, tx)
	if err != nil {
		return err
	}
	for _, e := range all {
		plain, err := v.open(e)
		if err != nil {
			continue
		}
		for _, value := range Forms(GuardedValue(plain)) {
			if !strings.Contains(content, value) {
				continue
			}
			if err := fn(Prefix+e.Name, value); err != nil {
				return err
			}
		}
	}
	return nil
}

func (v *Vault) guard(ctx context.Context, tx *sql.Tx, content string) error {
	return v.found(ctx, tx, content, func(ref, _ string) error {
		return fmt.Errorf("refused: this contains the value of %s; write the reference instead", ref)
	})
}

func (v *Vault) redact(ctx context.Context, tx *sql.Tx, content string) (string, error) {
	type match struct{ ref, value string }
	var matches []match
	err := v.found(ctx, tx, content, func(ref, value string) error {
		matches = append(matches, match{ref, value})
		return nil
	})
	// Longest first: replacing a value inside another would hide the outer one.
	slices.SortFunc(matches, func(a, b match) int { return len(b.value) - len(a.value) })
	for _, m := range matches {
		content = strings.ReplaceAll(content, m.value, "[redacted "+m.ref+"]")
	}
	return content, err
}
