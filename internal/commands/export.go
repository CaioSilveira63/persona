package commands

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"io"

	"github.com/CaioSilveira63/persona/internal/store"
)

// Export zips every file. The vault is never included.
func (a *App) Export(ctx context.Context, conn string) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	err := a.Store.Tx(ctx, func(tx *sql.Tx) error {
		nodes, err := a.Store.Walk(ctx, tx, "")
		if err != nil {
			return err
		}
		add := func(name string, n store.Node) error {
			w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: n.Updated})
			if err == nil {
				_, err = io.WriteString(w, n.Content)
			}
			return err
		}
		for _, n := range nodes {
			if n.Dir {
				if err := add(n.Path+"/", n); err != nil {
					return err
				}
			}
		}
		return a.Store.Files(ctx, tx, "", func(n store.Node) error { return add(n.Path, n) })
	})
	if err == nil {
		err = z.Close()
	}
	if err == nil {
		err = a.Store.Audit(ctx, conn, "export", "")
	}
	return buf.Bytes(), err
}
