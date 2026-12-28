# Install Persona

## Choose a path

| | Works with | You need |
|---|---|---|
| [On this computer](#on-this-computer) | Terminal agents on the same computer, such as Claude Code and Codex | Docker |
| [On a server with a domain](#on-a-server-with-a-domain) | Everything, including chat apps on the web and phone | A server with a public IPv4 address, ports 80 and 443 free, and a domain. Linux is recommended |
| [With a Cloudflare tunnel](#with-a-cloudflare-tunnel) | Everything, including chat apps on the web and phone | A machine that stays on, and a domain managed by Cloudflare. No open ports |

Chat apps connect from the internet, so they cannot reach `localhost`. If you use them, choose one of the last two.

All three need [Docker](https://docs.docker.com/get-started/get-docker/) with Compose, and Git. Check with `docker compose version`.

## On this computer

1. Get the files:

   ```sh
   git clone https://github.com/CaioSilveira63/persona.git
   cd persona
   cp .env.example .env
   ```

   Run the commands of this guide in this folder.

2. Create the key that encrypts your vault:

   ```sh
   openssl rand -base64 32
   ```

   If you do not have `openssl`, use Docker:

   ```sh
   docker run --rm alpine sh -c "head -c 32 /dev/urandom | base64"
   ```

3. Open `.env` in a text editor and paste the result after `PERSONA_VAULT_KEY=`, on the same line.

   **Save a copy of the key somewhere else**, such as a password manager. If you lose it, the secrets in the vault cannot be recovered. On Linux and macOS, run `chmod 600 .env` so that other users of the machine cannot read it.

4. If you want, set your time zone in the same file by removing the `#` from `PERSONA_TZ` and changing its value, for example `PERSONA_TZ=Europe/Lisbon`. It is used for the dates in projects. The default is UTC.

5. Start Persona:

   ```sh
   docker compose up -d
   ```

6. [Create your user](#create-your-user), then open <http://localhost:8080> and sign in.

Only this computer can open that address. Next: [connect an assistant](connect.md).

## On a server with a domain

This setup adds [Caddy](https://caddyserver.com), which gets the HTTPS certificate and renews it by itself. Use a Linux server with Docker Engine: Docker Desktop and rootless Docker can hide the addresses of visitors, and then failed logins by anyone would lock you out too. On those, prefer the tunnel.

1. Choose a host name, such as `persona.example.com`. In your domain's DNS settings, create an **A** record pointing it to the server's IPv4 address. Do not create an AAAA record: this setup answers only on IPv4.

2. Allow incoming connections on ports 80 and 443 in the firewall of the server and of your hosting provider. Nothing else may be using them.

3. On the server, follow steps 1 to 4 of [On this computer](#on-this-computer).

4. In `.env`, remove the `#` from these two lines and put in your host name, without `https://`:

   ```sh
   COMPOSE_FILE=compose.yaml:compose.caddy.yaml
   PERSONA_DOMAIN=persona.example.com
   ```

5. Start Persona and Caddy:

   ```sh
   docker compose up -d
   ```

6. [Create your user](#create-your-user), then open `https://persona.example.com`, with your host name, and sign in. The first visit may have to wait for the certificate.

Next: [connect an assistant](connect.md).

## With a Cloudflare tunnel

The tunnel connects from your machine to Cloudflare, so you do not open ports. Traffic passes through Cloudflare, which handles HTTPS. Menu names in Cloudflare may change.

1. In the Cloudflare dashboard, create a tunnel of the `cloudflared` type and copy its token. That is the long text at the end of the install command Cloudflare shows. Do not run that command: Persona starts the connector for you.

2. In the tunnel, add a public host name such as `persona.example.com`, with the service type **HTTP** and the address `persona:8080`, so the service is `http://persona:8080`.

3. In the settings of your domain in Cloudflare, turn on **Always Use HTTPS**. Persona refuses plain HTTP.

4. On your machine, follow steps 1 to 4 of [On this computer](#on-this-computer).

5. In `.env`, remove the `#` from these lines and fill them in. The host name goes without `https://`:

   ```sh
   COMPOSE_FILE=compose.yaml:compose.tunnel.yaml
   CLOUDFLARE_TUNNEL_TOKEN=your-token
   PERSONA_DOMAIN=persona.example.com
   ```

   There are two `COMPOSE_FILE` lines in the file; use the one for the tunnel. On Windows, write `;` instead of `:` between the file names.

6. Start Persona and the tunnel:

   ```sh
   docker compose up -d
   ```

7. [Create your user](#create-your-user), then open `https://persona.example.com`, with your host name, and sign in.

Next: [connect an assistant](connect.md).

## Create your user

Persona has one user and no default password. Nobody can sign in until you run this on the machine where Persona is:

```sh
docker compose exec persona /persona admin set-user yourname
```

Replace `yourname` with the name you want. The command asks for the password twice and shows nothing while you type. Use 12 characters or more.

Running it again replaces the user and password, signs out every browser and disconnects every app. Your notes and vault stay.

## Check that it works

1. `docker compose ps` should show `persona` as `healthy` within a minute.
2. `http://localhost:8080/health` on the same machine, or `https://persona.example.com/health` with your host name, should show `ok`.
3. After signing in, the sidebar should have an `index.md` file and a `personal` folder.

With Caddy or the tunnel, `http://localhost:8080` answers only the health check. Use the public address for everything else.

## Troubleshooting

To see what happened, run `docker compose logs`.

**Sign-in says "unauthorized", or the page does not work at `127.0.0.1`.**
Use exactly `http://localhost:8080`, or your public address. Persona refuses sign-ins from any other address.

**`required variable PERSONA_VAULT_KEY is missing a value`.**
The key is not in `.env`, or you are in another folder. Check that `.env` is next to `compose.yaml` and that the line starts with `PERSONA_VAULT_KEY=`, without `#`.

**The logs say `vault key must be 32 bytes in base64`.**
The key was cut or changed when pasted. Paste the whole output of the command. If you already stored secrets, use the original key, not a new one.

**The public address does not open.**
- `PERSONA_DOMAIN` must be only the host name, without `https://` or a path. After changing `.env`, run `docker compose up -d` again.
- With Caddy, check that the A record points to this server and that ports 80 and 443 are open. `docker compose logs caddy` shows certificate errors.
- With the tunnel, check that the service is `http://persona:8080` and that the token is complete. `docker compose logs cloudflared` shows connection errors.

**The page says "use https".**
Open the address with `https://`, and turn on Always Use HTTPS in Cloudflare.

**"Too many attempts; try again later" (error 429).**
Several logins failed. Wait at least 15 minutes, or see [Lockouts](maintain.md#lockouts).

**"Port is already allocated" or "address already in use".**
- For port 8080, set another in `.env`, such as `PERSONA_PORT=8090`, run `docker compose up -d`, and open `http://localhost:8090`.
- For ports 80 and 443, stop the other web server, or use the Cloudflare tunnel.

**Docker says the network overlaps with another one.**
Set `PERSONA_NET` in `.env` to the first three numbers of a free private network, such as `172.31.99`.
