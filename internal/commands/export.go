package commands

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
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
		for _, n := range nodes {
			name := n.Path
			if n.Dir {
				name += "/"
			}
			w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: n.Updated})
			if err != nil {
				return err
			}
			if n.Dir {
				continue
			}
			full, err := a.Store.Get(ctx, tx, n.Path)
			if err != nil {
				return err
			}
			if _, err := w.Write([]byte(full.Content)); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		err = z.Close()
	}
	if err == nil {
		err = a.Store.Audit(ctx, conn, "export", "")
	}
	return buf.Bytes(), err
}
