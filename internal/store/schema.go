package store

// schema1 is what migration 1 creates. It is history: change the tables with a
// new migration, never here.
//
// The tree and the contents live apart, so listing never reads a file. Content
// is the last column of versions for the same reason: SQLite reads a row from
// the left. There is no search index: reading a personal tree whole takes
// milliseconds, while an index cost most of the disk and of each write.
const schema1 = `
CREATE TABLE IF NOT EXISTS meta(key TEXT PRIMARY KEY, value INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS nodes(
  id INTEGER PRIMARY KEY, path TEXT NOT NULL UNIQUE, dir INTEGER NOT NULL, size INTEGER NOT NULL,
  rev INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS files(id INTEGER PRIMARY KEY, content TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS versions(
  id INTEGER PRIMARY KEY AUTOINCREMENT, path TEXT NOT NULL, at INTEGER NOT NULL,
  conn TEXT NOT NULL, op TEXT NOT NULL, content TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS versions_path ON versions(path, id);
CREATE INDEX IF NOT EXISTS versions_at ON versions(at);
CREATE TABLE IF NOT EXISTS vault(
  name TEXT PRIMARY KEY, description TEXT NOT NULL, nonce BLOB NOT NULL, data BLOB NOT NULL,
  updated_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS audit(
  id INTEGER PRIMARY KEY AUTOINCREMENT, at INTEGER NOT NULL, conn TEXT NOT NULL,
  action TEXT NOT NULL, target TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS user(id INTEGER PRIMARY KEY CHECK(id=1), name TEXT NOT NULL, hash TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS tokens(
  id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, hash BLOB NOT NULL UNIQUE,
  created_at INTEGER NOT NULL, expires_at INTEGER NOT NULL, last_used INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS grants(
  token_id INTEGER PRIMARY KEY, client TEXT NOT NULL, refresh BLOB NOT NULL UNIQUE,
  access_until INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS devices(
  id INTEGER PRIMARY KEY AUTOINCREMENT, label TEXT NOT NULL, hash BLOB NOT NULL UNIQUE,
  created_at INTEGER NOT NULL, last_used INTEGER NOT NULL);
`
