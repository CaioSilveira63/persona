# Install Persona

## macOS and Linux

```sh
curl -fsSL https://30doradus.dev/persona/install.sh | sh
```

This command works from the next release on. Until then, use [Docker](#docker).

This downloads Persona, starts it, and opens a page where you choose your username and password. From then on it starts when you log in.

Persona answers only on this computer, usually at <http://localhost:8080>. The installer shows the address. Next: [connect an assistant](connect.md).

- **Update:** run the same command again.
- **Remove:** run `persona uninstall`. Your data stays.
- **Lost the setup link?** Run `persona install`, which shows it again.

If the terminal does not find `persona`, use `~/.local/bin/persona`, or add `~/.local/bin` to your PATH.

Your notes, vault and settings are in one folder. [Back it up](maintain.md#with-the-installer).

| System | Folder |
|---|---|
| macOS | `~/Library/Application Support/persona` |
| Linux | `~/.local/share/persona` |

On Linux the installer needs systemd. Without it, the installer prints the command that runs Persona, for you to start in your own way.

## Windows

There is no installer for Windows yet. Use Docker.

## Docker

You need [Docker](https://docs.docker.com/get-started/get-docker/) with Compose, and Git.

1. Get the files, and run the next commands in this folder:

   ```sh
   git clone https://github.com/CaioSilveira63/persona.git
   cd persona
   cp .env.example .env
   ```

2. Create the key that encrypts your vault:

   ```sh
   docker run --rm alpine sh -c "head -c 32 /dev/urandom | base64"
   ```

3. In `.env`, paste it after `PERSONA_VAULT_KEY=`. Save a copy in a password manager: without the key, the secrets in the vault are lost.

4. Start Persona, and look for the setup link in its log:

   ```sh
   docker compose up -d
   docker compose logs persona
   ```

   Open the link to choose your username and password. It changes each time Persona restarts, so use the last one.

## Use it on your phone and on the web

Chat apps such as ChatGPT and Claude connect from the internet, so they need a public address. See [Remote access](remote-access.md).

## Troubleshooting

**Sign-in says "unauthorized".**
Open Persona at the address the installer showed, or at your public address. It refuses sign-ins from any other.

**"Too many attempts; try again later" (error 429).**
Wait 15 minutes, or see [Lockouts](maintain.md#lockouts).

**Docker: "port is already allocated".**
Set another in `.env`, such as `PERSONA_PORT=8090`, and run `docker compose up -d`.

**Docker: "vault key must be 32 bytes in base64".**
The key was cut when pasted. Paste the whole line. If you already stored secrets, use the original key, not a new one.
