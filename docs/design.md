# Design

What Persona does in detail, and the choices behind it. Goals: lean, secure, easy on resources and on agents' tokens. Projects have their own page, [projects.md](projects.md), and so does the web page, [web-ui.md](web-ui.md).

## Overview
- A single-user server that holds one person's context as a tree of concise markdown files, plus a vault. Agents reach it over MCP, terminals through a CLI, people through a web UI.
- One Go binary, one SQLite database, and a folder with the bytes of [files other than notes](files.md). The tree is virtual: its paths exist only in the database.
- `index.md` is the main file of a folder: its rule book. Agents get it when they list the folder.
- A new database starts with a root `index.md` with general rules, and an empty `/personal/` folder.
- Tool names, descriptions and messages are in English. Content can be in any language.

## MCP tools
Four tools instead of one per action, as agents already know shell commands:

- `read`: commands that change nothing, `vault get` included.
- `run`: commands that change the tree, projects or the vault. It also accepts the `read` ones.
- `write`: creates or overwrites a file.
- `edit`: replaces exact text in a file.

Errors say what is supported. Large results are cut and say how to narrow them.

## Terminal
- Persona parses the commands with `mvdan.cc/sh` and runs them itself; nothing reaches the host. Pipes, `;`, `&&` and heredocs only: no globs, brace expansion, variables, redirects or substitutions. The whole line is checked before any part runs.
- Commands: `ls tree cat grep find head tail history project vault mkdir mv rm restore help`.
- No current directory: paths start at the root.
- Output is capped at 30 000 characters, a call at 5 seconds, a file at 256 KB, the tree at 20 000 entries and all file content together at 64 MB.
- `ls` and `tree` attach the folder's `index.md`.
- `grep` uses Go (RE2) patterns; there is no search index. Every file is read, which takes about 10 ms for 2.4 MB of notes, while an index would cost most of the disk and of each save. Patterns that compile to more than 1000 instructions are refused.

## Files and history
- Overwriting requires the version shown on read (`[/path vN]`). This is explicit and stateless, so agents sharing one connection cannot overwrite each other unnoticed. `edit` matches the exact current text and takes the version optionally.
- `write` and `edit` take only `.md` files. Images, PDFs and others are stored whole; see [files.md](files.md).
- Every change keeps the previous version for 90 days, with the time and the connection. `history` lists 50 versions, `-n` up to 500.
- Moves and deletes are kept too; `restore <id>` puts a version back at its old path.
- `mv` rewrites the absolute links to what it moves.
- A new file has no previous version, so its author is recorded in the audit table (`file.create`).

## Storage
- `nodes` holds the tree (path, size, revision) and `files` the contents, so listing never reads a note.
- The schema version is SQLite's `user_version`. Missing migrations run when the server starts, in one transaction, so a failed one changes nothing. To change the schema, append a function to `migrations` (`internal/store/migrate.go`). An earlier program cannot read the result.
- A backup is `PERSONA BACKUP 1`, a header with the date and the encrypted private key, then an [age](https://age-encryption.org) file holding a tar: manifest, vault, database, files. The code is in `internal/backup`.
- Setting the password creates a key pair. The public key locks backups, so making one asks for nothing. The private key is stored only encrypted with the password (scrypt), and a copy goes in each backup. An account from before this gets its pair at the next sign-in.
- Vault values are in the backup under that encryption, and are encrypted again with the server's own key on restore.
- A restore keeps the current password, connections and audit log, so it cannot revive a revoked connection. The parts are replaced in one transaction.
- The last use of a connection or device is exact to a minute, so a read does not write to the disk.

## Projects
- Creation times have one-second precision; an item created in the same second gets the next free one.
- A title or decision given without quotes is joined from its words. A text starting with `-` needs `--` before it.
- The card shows 20 open tasks and the 10 newest decisions, and `ls /` 30 projects, each with the command that lists the rest.
- `ls /` and `project list` show the date of `now`, and the description when there is no `now`. The order is by last change of the file.
- Labels are matched ignoring case. `--now ''` clears the text. The root cannot be a project.
- `project.json` cannot be renamed and no other file can take its name, so its content is always written by the commands.
- The guard and the redaction of vault values also look for the value as JSON escapes it.
- Times follow the `TZ` variable (`PERSONA_TZ` in `.env`), UTC by default. The time zone data is embedded in the binary, as the image has none.

## Vault
- Entries live outside the tree. Files hold references, `vault:<name>`; the vault knows nothing about the files.
- Names are flat (no slashes). A new entry needs a one-line description, stored in the clear; a new value keeps it. Entries are not renamed, as that would break references.
- AES-256-GCM, with the entry name bound as associated data. The key comes from an environment variable or a file, never from the database.
- A different valid key does not stop the server: it logs how many entries it cannot read. See [the vault key](maintain.md#the-vault-key).
- A value from stdin or a heredoc loses the final line break only when it is a single line; multi-line values such as keys keep it.
- Writes containing a stored value of 8 characters or more are refused; `vault set` warns if files already contain it. Shorter values are not checked.
- Versions kept in history have stored values replaced by `[redacted vault:...]`, both when a version is saved and on `vault set`.
- Entries have no history: `set` and `rm` are final. Before replacing or removing one, clear the old value from any file that still holds it: afterwards it is no longer recognized, so history would keep it.
- `vault get` is available through `read` and returns the value to the agent; every read is recorded in the audit table.
- `vault link` returns `/reveal/<name>`, which opens the Vault of the web UI: it needs a signed-in browser and a click.
- `persona run` hands a value to a program through its environment. It replaces its own process with the program, which Windows does not support.

## Authentication
- One user, created on the first visit with a one-time setup code, or on the server with `persona admin set-user`. The code comes from `PERSONA_SETUP_CODE`, or from the log when that is not set. Whoever is authenticated has full access; everyone else gets nothing.
- Passwords use argon2id (32 MiB, t=3) and have 12 to 256 characters.
- 5 failures lock a source for 15 minutes (doubling); 40 across all sources lock every new login for 15 minutes, except from addresses that already logged in since the last restart. Existing connections keep working; restarting the server clears locks.
- Tokens: 256-bit, stored as SHA-256, 90 days by default, 366 at most, 50 connections at most. Creating one needs the password or access to the server; a token can only list and revoke.
- Setting the password revokes all connections.
- Web logins are kept per device: a 256-bit cookie stored as SHA-256, ending after 90 days unused, 50 devices at most. A password change signs the others out.
- The web API needs the `X-Persona-Web` header and, when the browser sends one, an `Origin` equal to the base URL; the cookie is `SameSite=Strict`.

## Sign-in for apps (OAuth)
- Persona is its own authorization server: discovery metadata, open dynamic client registration (nothing stored), authorization code with PKCE S256, public clients only. Client ID metadata documents are not supported, as they would make the server fetch URLs.
- The sign-in screen asks username, password and the connection name every time, and shows where the app will return. Redirects must be HTTPS or localhost.
- Access tokens last 1 hour and only work on `/mcp`. The refresh token rotates; the connection ends after 90 days unused. Reuse of an old refresh token is refused but does not end the connection.
- The name is what history records. It cannot be changed; disconnect and connect again. Two connections may share a name.

## Protocol and deployment
- MCP: stateless Streamable HTTP with JSON replies, written directly (no SDK). `persona mcp` bridges stdio to it.
- The server trusts `CF-Connecting-IP` only from the configured proxy. When a proxy is required, any other machine gets only `/health`.
- The Caddy and Cloudflare setups give the proxy a fixed address on a private Docker network. Caddy sets the header itself, replacing what the client sent.
- Container: `scratch` image, user 99:100, read-only, no capabilities.
- The zip export has every note and file and leaves the vault out.
