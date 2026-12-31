package vault

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/CaioSilveira63/persona/internal/store"
)

// Plain is an entry with its value, as it travels inside an encrypted backup.
type Plain struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Value       string    `json:"value"`
	Updated     time.Time `json:"updated"`
}

// Reveal decrypts entries for a backup.
func (v *Vault) Reveal(entries []store.Secret) ([]Plain, error) {
	out := []Plain{}
	for _, e := range entries {
		value, err := v.open(e)
		if err != nil {
			return nil, fmt.Errorf("%w: remove it, or leave the vault out of the backup", err)
		}
		out = append(out, Plain{e.Name, e.Description, value, e.Updated})
	}
	return out, nil
}

// Fill puts entries, encrypted with the current key, in another database.
func (v *Vault) Fill(ctx context.Context, db *store.Store, entries []Plain) error {
	return db.Tx(ctx, func(tx *sql.Tx) error {
		for _, e := range entries {
			if !entryName.MatchString(e.Name) {
				return fmt.Errorf("the backup has a bad vault entry name")
			}
			nonce, data, err := v.seal(e.Name, e.Value)
			if err != nil {
				return err
			}
			if err := db.PutSecret(ctx, tx, store.Secret{Name: e.Name, Description: e.Description, Nonce: nonce, Data: data}); err != nil {
				return err
			}
		}
		return nil
	})
}
