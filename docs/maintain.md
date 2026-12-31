# Maintain Persona

## With the installer

- **Update:** [make a backup](#backups), then run the [install command](install.md#macos-and-linux) again.
- **Stop:** `persona uninstall`. Your data stays, and `persona install` starts it again.
- **Settings:** edit `persona.env` in the [data folder](install.md#macos-and-linux), then run `persona install`. [Settings of the program](#settings-of-the-program) lists the variables.
- **Back up and restore:** use [Settings](#backups). To move everything to another computer, stop Persona, copy the whole data folder, put it in the same place there and run `persona install`. The copy holds the key of your vault, so anyone who has it can read your secrets.
- **Forgotten password:** `persona admin set-user yourname`. It signs out every browser and disconnects every app.
- **Clear login locks:** `persona install`, which restarts it.

The rest of this page is for Docker, except where it says otherwise.

## Backups

A backup is one encrypted file with your notes, projects, files, history and vault. **Persona keeps no copies and has no schedule**: make one regularly and before each update, and keep it on another machine.

**Make one**

- In **Settings**, press **Full backup**, or **Choose what to include** to pick notes, files or vault.
- From a [signed-in terminal](connect.md#command-line), run `persona backup [file] [--only notes,files,vault]`. This is the one to schedule.

A backup opens only with the password your account had when it was made, even if you change it later. Nobody can recover a forgotten one. After updating from version 0.2 or earlier, sign in with your password once before the first backup.

**Put one back**

- In **Settings**, press **Restore from a file**. You pick which parts to restore.
- On the server, while Persona runs: `persona admin restore <file> [notes,files,vault]`. With Docker, copy the file in first:

  ```sh
  docker run --rm -v persona_data:/data -v "$PWD":/backup:ro alpine install -o 99 -g 100 -m 600 /backup/my.personabackup /data/
  docker compose exec persona /persona admin restore /data/my.personabackup
  docker run --rm -v persona_data:/data alpine rm /data/my.personabackup
  ```

Each part you pick replaces the current one entirely, and the others stay. Nothing changes unless the whole file is good. Your password, browsers, connected apps and storage limits stay as they are, so a connection you revoked does not return.

On a new machine, install Persona, create your user, restore, and connect your apps again. The vault key may be a different one.

**From version 0.2 or earlier:** the `.db` files those versions made can still be restored, with the vault key they were made with. Persona no longer makes the daily copies in the `backups` folder. It does not delete the ones already there; delete them when you no longer need them, as their notes are not encrypted.

**If the database is damaged** and Persona does not start: stop it, move `persona.db`, `persona.db-wal` and `persona.db-shm` out of the data folder, start it, create your user and restore a backup.

## With Docker

Run these commands in the `persona` folder, on the machine where it is installed. On Windows, use PowerShell, and write `"${PWD}:/backup"` where a command has `"$PWD":/backup`, and `"${PWD}:/backup:ro"` where it has `"$PWD":/backup:ro`.

To stop Persona, run `docker compose down`; to start it again, `docker compose up -d`. Your data stays in a Docker volume named `persona_data`. Never add `-v` to `docker compose down`: it deletes that volume.

## Update

[Make a backup](#backups) or [copy everything](#copy-everything) first if you may want to go back to the older version. Then:

```sh
git pull
docker compose pull
docker compose up -d
```

To stay on one release, set `PERSONA_VERSION` in `.env`, without the `v`, for example `PERSONA_VERSION=1.2.3`. The [releases page](https://github.com/CaioSilveira63/persona/releases) lists them. If you need to go back to an older version, [restore the copy](#restore-the-copy) you made before updating: it may not read a database that a newer one changed.

## Copy everything

An alternative to a [backup](#backups) that also keeps the password and connections. You need two things: the data and the vault key.

1. Save the data. Persona is stopped for a moment, so the copy is complete:

   ```sh
   docker compose stop persona
   docker run --rm -v persona_data:/data:ro -v "$PWD":/backup alpine tar czf /backup/persona-backup.tgz -C /data .
   docker compose start persona
   ```

   This creates `persona-backup.tgz` in the current folder and replaces an earlier one with that name.

2. Move the file to another place. Your notes in it are not encrypted, so keep it private.

3. Keep a copy of `.env`, or at least of `PERSONA_VAULT_KEY`, **apart from the backup**. The backup does not contain the key.

**Export all files** in Settings and `persona export` give you a zip of your notes and files, not encrypted. It has no vault, history or connections, so it does not replace a backup.

## Restore the copy

This replaces all current data with the backup. Put `persona-backup.tgz` in the `persona` folder. On a new machine, first get the files as in the [install guide](install.md), use the same `PERSONA_VAULT_KEY` in `.env`, and skip the second command.

```sh
docker compose down
docker volume rm persona_data
docker compose create
docker run --rm -v persona_data:/data -v "$PWD":/backup:ro alpine tar xzf /backup/persona-backup.tgz -C /data
docker compose up -d
```

Check that you can sign in, open a note and show a vault value.

The password and connections also return to how they were. If you revoked a connection or changed the password after that backup, [set the password again](#reset-the-password), which disconnects everything.

## The vault key

`PERSONA_VAULT_KEY` encrypts the values in the vault.

- **If you lose it, the secrets are lost.** Nobody can recover them. Your notes, projects and history are not affected.
- **A wrong key does not stop Persona.** With a different valid key it lists the entries and says in its log how many it cannot read, but the old values cannot be read: `cannot be decrypted with the current key`. Put the original key back in `.env` and run `docker compose up -d`; the old values become readable again.
- **Do not store new secrets while the key is wrong.** They are encrypted with the new key, and the original key cannot read them.

There is no command to change the key. To do it, write down every value while the old key works, change the key, and set each value again.

## Reset the password

If you know the password, use **Change password** in Settings. If you forgot it:

```sh
docker compose exec persona /persona admin set-user yourname
```

Both sign out the other browsers and disconnect every app and CLI. Notes and vault stay. Connect your apps again afterwards.

## Lockouts

Error 429, "too many attempts; try again later", means that logins are locked:

- **One address:** 5 failures lock it for 15 minutes. Each new lock lasts twice as long, up to 16 hours.
- **Everyone:** 40 failures from all addresses within 15 minutes lock new logins for 15 minutes. Addresses that signed in since Persona started are not affected.

Apps and browsers already connected keep working. To clear the locks at once:

```sh
docker compose restart persona
```

Without a proxy, all browsers and tools on your computer may count as one address.

## Revoke a connection

In **Settings**, press **Disconnect** next to an app, CLI or browser. If you cannot sign in, use the server:

```sh
docker compose exec persona /persona admin token list
docker compose exec persona /persona admin token revoke 3
docker compose exec persona /persona admin token revoke all
```

Replace `3` with the number from the list.

These cover apps and CLIs, not browsers. To sign out browsers too, [reset the password](#reset-the-password). From a signed-in CLI, `persona token list` and `persona token revoke <id>` do the same for one connection.

Apps that signed in and browsers are disconnected after 90 days without use. Access keys and CLI logins end on a fixed date, 90 days after they are created unless you chose another.

If a connection may have been misused, revoke it and also replace the secrets in the vault: it could read them all.

## Settings in `.env`

After a change, run `docker compose up -d`. If you change the address, sign in again and add the new link to your apps.

| Variable | Default | Meaning |
|---|---|---|
| `PERSONA_VAULT_KEY` | required | Key of the vault: 32 random bytes in base64 |
| `PERSONA_PORT` | `8080` | Port on this machine |
| `PERSONA_TZ` | `UTC` | Time zone for the dates in projects, such as `Europe/Lisbon`. An unknown name counts as UTC |
| `PERSONA_VERSION` | `latest` | Version of the image |
| `COMPOSE_FILE` | `compose.yaml` | Adds Caddy or the tunnel; see [Remote access](remote-access.md) |
| `PERSONA_DOMAIN` | none | Public host name, without `https://`. Required with Caddy or the tunnel |
| `CLOUDFLARE_TUNNEL_TOKEN` | none | Token of the tunnel. Required with the tunnel |
| `PERSONA_NET` | `172.31.231` | First three numbers of the private network used with Caddy or the tunnel |

## Settings of the program

The compose files set these for you. You need them only to run the program in another way.

| Variable | Default | Meaning |
|---|---|---|
| `PERSONA_VAULT_KEY` | none | Key of the vault. The server needs this or the next one |
| `PERSONA_VAULT_KEY_FILE` | none | File holding the key, used in place of `PERSONA_VAULT_KEY` |
| `PERSONA_DB` | `/data/persona.db` | Database file. [Stored files](files.md) go in the `files` folder beside it |
| `PERSONA_LISTEN` | `:8080` | Address and port the server listens on |
| `PERSONA_BASE_URL` | `http://localhost:8080` | Address people and apps use. Sign-ins from any other are refused |
| `PERSONA_PROXY_IP` | none | Address of the reverse proxy. Only its `CF-Connecting-IP` header is trusted, so the proxy must set that header itself |
| `PERSONA_REQUIRE_PROXY` | off | With `true`, connections from other machines that do not come through the proxy get only the health check |
| `PERSONA_SETUP_CODE` | random, shown in the log | Code of the setup link, 16 characters or more. Used only while there is no user |
| `TZ` | UTC | Time zone for the dates in projects |
| `PERSONA_CONFIG` | `persona/config.json` in your user's settings folder | Where the CLI keeps its login |
