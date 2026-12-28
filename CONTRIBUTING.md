# Contributing

Bug reports and small fixes are welcome. For a larger change, please open an issue first. Report security problems [in private](SECURITY.md#report-a-vulnerability).

## Set up

You need Go 1.26 or later and Node.js 22.

The web UI is embedded in the Go binary and some tests need it, so build it before testing:

```sh
cd web
npm ci
npm test
npm run build
cd ..
go vet ./...
go test ./...
```

## Run from source

```sh
export PERSONA_DB=/tmp/persona-dev.db
export PERSONA_VAULT_KEY=$(openssl rand -base64 32)
go run ./cmd/persona admin set-user dev
go run ./cmd/persona serve
```

Open <http://localhost:8080>. The key changes with each new shell, so secrets saved in an earlier one cannot be read; that is fine for tests.

To work on the web UI with live reload, start the server with `PERSONA_BASE_URL=http://localhost:5173`, run `npm run dev` in `web`, and open <http://localhost:5173>. The server refuses sign-ins from any other address.

To try the container with your changes, follow the [install guide](docs/install.md#on-this-computer) and start it with `docker compose up -d --build`.

## Send a change

- Keep it to one subject, and add tests for new behaviour.
- One responsibility per file; follow the style of the code around it. The rules are in [AGENTS.md](AGENTS.md).
- Update the documentation when commands, settings or screens change.
- If you add, remove or update a dependency that ships in the binary or the web UI, update [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).

Contributions are under the [MIT licence](LICENSE).
