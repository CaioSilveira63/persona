package commands

import (
	"archive/zip"
	"context"
	"database/sql"
	"io"
	"strings"

	"github.com/CaioSilveira63/persona/internal/store"
)

// Export writes every note and file as a zip. The vault is never included. The
// notes are gathered first, so a slow download does not hold the database.
func (a *App) Export(ctx context.Context, conn string) (func(io.Writer) error, error) {
	done := a.Reading()
	var nodes []store.Node
	err := a.Store.Tx(ctx, func(tx *sql.Tx) error {
		all, err := a.Store.Walk(ctx, tx, "")
		if err != nil {
			return err
		}
		for _, n := range all {
			if n.Dir || n.Hash != "" {
				nodes = append(nodes, n)
			}
		}
		return a.Store.Files(ctx, tx, "", func(n store.Node) error {
			nodes = append(nodes, n)
			return nil
		})
	})
	if err == nil {
		err = a.Store.Audit(ctx, conn, "export", "")
	}
	if err != nil {
		done()
		return nil, err
	}
	return func(w io.Writer) error {
		defer done()
		z := zip.NewWriter(w)
		for _, n := range nodes {
			if err := a.exportNode(ctx, z, n); err != nil {
				return err
			}
		}
		return z.Close()
	}, nil
}

func (a *App) exportNode(ctx context.Context, z *zip.Writer, n store.Node) error {
	h := &zip.FileHeader{Name: n.Path, Method: zip.Deflate, Modified: n.Updated}
	if n.Dir {
		h.Name += "/"
	}
	w, err := z.CreateHeader(h)
	if err != nil {
		return err
	}
	if n.Hash == "" {
		_, err = io.Copy(w, strings.NewReader(n.Content))
		return err
	}
	body, err := a.Bucket.Open(ctx, n.Hash)
	if err != nil {
		return err
	}
	defer body.Close()
	_, err = io.Copy(w, body)
	return err
}
