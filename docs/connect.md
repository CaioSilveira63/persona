# Connect an assistant

Persona speaks MCP, the protocol AI apps use to reach outside tools. The link to add is your Persona address followed by `/mcp`:

- on this computer: `http://localhost:8080/mcp`
- on a public address: `https://persona.example.com/mcp`, with your host name

**Settings** in the web page shows your link with a copy button. Chat apps on the web and phone need the public address.

While connecting, a Persona page asks for a name for the connection, your username and your password. The name appears in the history of the changes it makes, and lets you disconnect it later. Check where the page says it will return, and continue only if you started it.

Every connection has full access to your files and vault. See [Security](../SECURITY.md#limits-to-know).

The steps below were checked in December 2026. Menus belong to each app and may change, and some options depend on your plan or organization.

## Claude

This works for Claude on the web, desktop and phone, and needs a public address.

1. On claude.ai, open **Customize**, then **Connectors**: <https://claude.ai/customize/connectors>.
2. Choose **+ Add**, then **Add custom connector**, paste the link and continue.
3. Keep the sign-in method as OAuth, add it, then press **Connect**.
4. On the Persona page that opens, type a name such as `Claude` and allow access.

## ChatGPT

This needs a public address.

1. On the web, open the plugins page: <https://chatgpt.com/plugins>. Custom servers may need developer mode, depending on your plan.
2. Press **+**, choose **Add custom MCP server**, and paste the link as the server URL.
3. Choose OAuth, accept the warning and create the plugin, then install it.
4. On the Persona page that opens, type a name such as `GPT` and allow access.

## Claude Code

Use your link in place of the one below:

```sh
claude mcp add --transport http --scope user persona http://localhost:8080/mcp
claude mcp login persona
```

The second command opens the browser, where you name the connection.

## Codex

Use your link in place of the one below:

```sh
codex mcp add persona --url http://localhost:8080/mcp
codex mcp login persona
```

The second command opens the browser, where you name the connection.

## Other MCP clients

- **The client can open a sign-in page:** add the link as a remote server (Streamable HTTP) with OAuth. Persona supports dynamic client registration, so no client ID is needed.
- **The client accepts a header:** in **Settings**, open **Apps that cannot open a sign-in page** and create an access key. Add the link with the header `Authorization: Bearer <key>`. The key is shown once and lasts 90 days.
- **The client only starts local programs (stdio):** install the [CLI](#command-line) and sign in, then set the command to `persona` with the argument `mcp`. Many clients use this format:

  ```json
  {
    "mcpServers": {
      "persona": { "command": "persona", "args": ["mcp"] }
    }
  }
  ```

  If the client cannot find the program, use its full path. The access token stays in the CLI's own settings.

## Try it

Ask the assistant something like "List the root of my Persona and tell me what is there", then "Save in Persona that I prefer short answers". The new note should appear in the web page.

## Command line

The `persona` program lets you use the same files, projects and vault from a terminal on any computer that reaches your server. It works on Linux, macOS and Windows, except for `persona run`, which does not work on Windows.

### Install

**From a release.** On Linux or macOS, take the file for your system from the [latest release](https://github.com/CaioSilveira63/persona/releases/latest). The names are `persona-linux-amd64`, `persona-linux-arm64`, `persona-darwin-amd64` (Intel Mac) and `persona-darwin-arm64` (Apple silicon Mac). For example:

```sh
curl -fLO https://github.com/CaioSilveira63/persona/releases/latest/download/persona-darwin-arm64
chmod +x persona-darwin-arm64
sudo mkdir -p /usr/local/bin
sudo mv persona-darwin-arm64 /usr/local/bin/persona
```

On Windows, download `persona-windows-amd64.exe` or `persona-windows-arm64.exe`, rename it to `persona.exe` and put it in a folder listed in your `PATH`.

`SHA256SUMS` in the same release has the checksums of the programs. They are not signed, so your system may warn you when you open one downloaded with a browser.

**With Go 1.26 or later:**

```sh
go install github.com/CaioSilveira63/persona/cmd/persona@latest
```

This puts `persona` in the `bin` folder of your Go path. It is meant for the CLI only: a server installed this way has no web page.

### Sign in

```sh
persona login https://persona.example.com
```

Use `http://localhost:8080` if Persona is on the same computer. Other addresses must use HTTPS. The login lasts 90 days; use `--days` for another duration, up to 366, and `--name` to name the connection.

`persona logout` ends it.

### Use

```sh
persona ls /
persona cat /index.md
echo "# Wines I like" | persona write /personal/wines.md
persona edit /personal/wines.md "Wines I like" "Favourite wines"
persona grep -ri wine /personal
persona project create /trip "A week in Lisbon"
persona project task add /trip "Book the hotel" --priority high
persona put plan.png /house/
persona get /house/plan.png
persona backup
persona export
```

`persona export` saves your notes and files as a zip, without the vault. `persona backup` saves everything in one encrypted file; see [Backups](maintain.md#backups). `persona help` lists the commands for files, projects and the vault, and `persona --help` those of the CLI itself.

To overwrite a file, pass the version that `persona cat` shows, for example `persona write /personal/wines.md --version 4 < wines.md`. This stops you from replacing a change you have not seen.

For secrets:

```sh
persona vault set app-x-token -d "Deploy token"
persona run --env TOKEN=vault:app-x-token -- ./deploy.sh
```

The first command asks for the value without showing it. `persona run` starts the program with the secret in an environment variable, without printing it. It does not work on Windows.

## Disconnect

In **Settings**, press **Disconnect** next to the connection. It loses access right away. Other ways are in [Maintain](maintain.md#revoke-a-connection).
