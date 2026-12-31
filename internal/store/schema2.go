package store

import (
	"context"
	"database/sql"
)

// schema2 is migration 2: files other than notes. Their bytes are in a bucket;
// blobs says what each one is. A node with a hash is such a file, and has no row
// in files. version_files does the same for kept versions.
const schema2 = `
CREATE TABLE blobs(
  hash TEXT PRIMARY KEY, size INTEGER NOT NULL, type TEXT NOT NULL, bucket TEXT NOT NULL) WITHOUT ROWID;
ALTER TABLE nodes ADD COLUMN hash TEXT NOT NULL DEFAULT '';
CREATE INDEX nodes_hash ON nodes(hash) WHERE hash<>'';
CREATE TABLE version_files(version INTEGER PRIMARY KEY, hash TEXT NOT NULL);
CREATE TABLE backup_key(id INTEGER PRIMARY KEY CHECK(id=1), public TEXT NOT NULL, private BLOB NOT NULL);
`

func addFiles(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, schema2)
	return err
}
