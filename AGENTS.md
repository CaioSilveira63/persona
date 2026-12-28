# Persona

A self-hosted context server for one person: markdown files, projects and a vault, reached by AI agents over MCP, by terminals through a CLI and by people through a web UI. One Go binary with SQLite.

## Read first
- [README.md](README.md): what it is and where the code lives.
- [docs/design.md](docs/design.md): how it behaves and why. Also [docs/projects.md](docs/projects.md) and [docs/web-ui.md](docs/web-ui.md).
- [CONTRIBUTING.md](CONTRIBUTING.md): setup and tests.

## Code organization
- One responsibility per file, in an organized folder structure. Prefer small, readable files over a few huge ones with vague scope.
- Use judgment: do not split things that clearly belong together.

## Principles
- Stay lean: few dependencies, few resources, compact output that costs agents few tokens.
- Persona is single-user. Do not add accounts or permission levels without an agreed issue.
- Errors say what to do instead.
- Vault values never enter files, history, the search index, logs, URLs or error messages.
- Never run commands from agents on the host.
- Persona has no opinion on which notes exist or how they are organized. Such rules belong in the user's `index.md` files.

## Before finishing
- Build the web UI first (`npm ci && npm run build` in `web`), as the Go tests need it. Then run `npm test` in `web`, and `go vet ./...` and `go test ./...` at the root.
- Add tests for new commands, tools and security rules.
- Update the docs when behaviour changes. The help texts in `internal/commands/help.go` and the examples in `docs/projects.md` must agree.
- Use invented names and data in examples and tests, never real personal content.
