# Persona

**Your context, in one place, for every AI assistant you use.**

Persona is a small server you run yourself. It keeps what your assistants should know about you: preferences, notes, projects, and the passwords and tokens they need for their work. Claude, ChatGPT, Claude Code, Codex and other tools that support MCP can all read and update the same context, so you do not have to explain yourself again in each one.

It is made for one person. Everything lives in one database file on your machine.

> **Where will you use it?**
> Chat apps on the web or a phone connect from the internet, so they need Persona at a public HTTPS address. Terminal agents such as Claude Code and Codex, on the same computer as Persona, can use `localhost`. You can start on your computer and move to a server later.

## What it does

- **Notes as files.** Your context is a tree of markdown files. Assistants find their way with familiar commands such as `ls`, `cat` and `grep`, which Persona interprets itself; nothing runs on the host.
- **A guide in each folder.** An `index.md` tells assistants how that folder is organized. They get it when they list the folder.
- **Projects.** Status, tasks, decisions and links in the same shape everywhere, so an assistant sees what you have under way in its first call.
- **A vault.** Passwords and tokens are encrypted and kept out of your notes, which mention them only by name.
- **History.** Previous versions of files, deleted ones included, are kept for 90 days and can be restored.
- **A web page to manage it all.** Read and edit notes, see projects, manage the vault, and disconnect any assistant.

## Quickstart

You need [Docker](https://docs.docker.com/get-started/get-docker/) with Compose, and Git. This runs Persona on your own computer; for a public address, see the [install guide](docs/install.md).

1. Get the files:

   ```sh
   git clone https://github.com/CaioSilveira63/persona.git
   cd persona
   cp .env.example .env
   ```

2. Create the key that encrypts your vault:

   ```sh
   openssl rand -base64 32
   ```

   Open `.env` in a text editor and paste the result after `PERSONA_VAULT_KEY=`. Save a copy somewhere safe, such as a password manager: without this key, the secrets in the vault are lost.

3. Start Persona:

   ```sh
   docker compose up -d
   ```

4. Create your user. Choose a name; the command asks for a password of at least 12 characters.

   ```sh
   docker compose exec persona /persona admin set-user yourname
   ```

5. Open <http://localhost:8080> (not `127.0.0.1`) and sign in.

## Connect an assistant

Settings in the web page shows your link, which ends in `/mcp`, and the steps for each app. For Claude Code on the same computer:

```sh
claude mcp add --transport http --scope user persona http://localhost:8080/mcp
claude mcp login persona
```

A Persona page opens, where you sign in and name the connection. Then ask the assistant to read your Persona context, or to save something about you there.

Steps for the other apps and for the command line are in [Connect](docs/connect.md).

## Guides

- [Install](docs/install.md): on this computer, on a server with a domain, or with a Cloudflare tunnel
- [Connect](docs/connect.md): Claude, ChatGPT, Claude Code, Codex, other MCP clients and the CLI
- [Maintain](docs/maintain.md): update, back up, restore, reset the password, settings
- [Security](SECURITY.md): how it protects your data, its limits, and how to report a problem

An assistant that reads something from Persona sends it to the company that runs its model. Every connection has full access, vault included. Read [Security](SECURITY.md) before storing anything sensitive.

## How it is built

Persona is one Go program with a SQLite database. The same binary is the server, its administration tool and the command-line client. The web page is written in Svelte and embedded in the binary.

| Folder | Holds |
|---|---|
| `cmd/persona` | the program: server, CLI, administration |
| `internal/server` | MCP, sign-in for apps, CLI API, web API |
| `internal/commands`, `internal/shell` | the commands assistants use, and their parser |
| `internal/project` | the format of `project.json` |
| `internal/store`, `internal/vpath`, `internal/links` | database, paths, links between files |
| `internal/vault`, `internal/auth` | encryption of secrets; passwords, tokens, login limits |
| `internal/cli`, `internal/admin` | the remote client; commands run on the server |
| `web`, `internal/webui` | the web page, and its built form inside the binary |

More in [Design](docs/design.md), [Projects](docs/projects.md) and [Web UI](docs/web-ui.md). To run it from source or send a change, see [Contributing](CONTRIBUTING.md).

## Footprint

Measured with `bench/bench.py` on a tree of 1,000 notes (2.4 MB) and 20 projects, one request at a time over HTTP.

| | |
|---|---|
| Program, web page and database engine included | about 12 MB |
| Memory | 16 MB when started, 26 MB after the benchmark |
| CPU when idle | none measurable |
| Read a note | 0.5 ms |
| Edit a note | 1.2 ms |
| Search every note | 9 ms, 15 ms ignoring case |
| Web page, first visit | about 100 KB, fonts included; the editor adds 152 KB with the first note |

## Licence

[MIT](LICENSE). The software Persona includes is listed in [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
