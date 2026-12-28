package vault

import (
	"context"
	"database/sql"
	"encoding/base64"
	"path/filepath"
	"testing"

	"github.com/CaioSilveira63/persona/internal/store"
)

func TestMigrateProjectEntries(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	v, err := New(db, key)
	if err != nil {
		t.Fatal(err)
	}
	nonce, data, err := v.seal("ops/tok", "old-secret-value")
	if err != nil {
		t.Fatal(err)
	}
	err = db.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `CREATE TABLE secrets(project TEXT, name TEXT, nonce BLOB, data BLOB, updated_at INTEGER)`)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO secrets VALUES('ops','tok',?,?,1)`, nonce, data); err != nil {
			return err
		}
		_, err = db.Put(ctx, tx, "a.md", "use vault:ops/tok. not vault:ops/other", "t", "write")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if v, err = New(db, key); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Get(ctx, "ops-tok", "t"); err != nil || got != "old-secret-value" {
		t.Fatal(got, err)
	}
	err = db.Tx(ctx, func(tx *sql.Tx) error {
		n, err := db.Get(ctx, tx, "a.md")
		if err == nil && n.Content != "use vault:ops-tok. not vault:ops/other" {
			t.Fatal(n.Content)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
