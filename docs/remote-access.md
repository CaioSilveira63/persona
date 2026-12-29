# Remote access

Installed on your computer, Persona answers only there. That is enough for Claude Code, Codex and other apps on the same computer. Chat apps on the web and phone need it at a public HTTPS address.

Both ways below run Persona with Docker and need a domain:

- [Your own server](#your-own-server): a machine with a public IPv4 address, with ports 80 and 443 free.
- [Cloudflare tunnel](#cloudflare-tunnel): any machine that stays on, without opening ports. The domain must be managed by Cloudflare.

## Your own server

This setup adds [Caddy](https://caddyserver.com), which gets the HTTPS certificate and renews it by itself. Use a Linux server with Docker Engine: Docker Desktop and rootless Docker can hide the addresses of visitors, and then failed logins by anyone would lock you out too. On those, prefer the tunnel.

1. Choose a host name, such as `persona.example.com`. In your domain's DNS settings, create an **A** record pointing it to the server's IPv4 address. Do not create an AAAA record: this setup answers only on IPv4.

2. Allow incoming connections on ports 80 and 443 in the firewall of the server and of your hosting provider. Nothing else may be using them.

3. On the server, follow steps 1 to 3 of [Docker](install.md#docker).

4. In `.env`, remove the `#` from these two lines and put in your host name, without `https://`:

   ```sh
   COMPOSE_FILE=compose.yaml:compose.caddy.yaml
   PERSONA_DOMAIN=persona.example.com
   ```

5. Start Persona and Caddy:

   ```sh
   docker compose up -d
   ```

6. Create your user with the setup link, as in the last step of [Docker](install.md#docker). It now starts with your host name. The first visit may have to wait for the certificate.

Next: [connect an assistant](connect.md).

## Cloudflare tunnel

The tunnel connects from your machine to Cloudflare, so you do not open ports. Traffic passes through Cloudflare, which handles HTTPS. Menu names in Cloudflare may change.

1. In the Cloudflare dashboard, create a tunnel of the `cloudflared` type and copy its token. That is the long text at the end of the install command Cloudflare shows. Do not run that command: Persona starts the connector for you.

2. In the tunnel, add a public host name such as `persona.example.com`, with the service type **HTTP** and the address `persona:8080`, so the service is `http://persona:8080`.

3. In the settings of your domain in Cloudflare, turn on **Always Use HTTPS**. Persona refuses plain HTTP.

4. On your machine, follow steps 1 to 3 of [Docker](install.md#docker).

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

7. Create your user with the setup link, as in the last step of [Docker](install.md#docker). It now starts with your host name.

Next: [connect an assistant](connect.md).

## Troubleshooting

**The public address does not open.**
- `PERSONA_DOMAIN` must be only the host name, without `https://` or a path. After changing `.env`, run `docker compose up -d` again.
- With Caddy, check that the A record points to this server and that ports 80 and 443 are open. `docker compose logs caddy` shows certificate errors.
- With the tunnel, check that the service is `http://persona:8080` and that the token is complete. `docker compose logs cloudflared` shows connection errors.

**The page says "use https".**
Open the address with `https://`, and turn on Always Use HTTPS in Cloudflare.

**Port 80 or 443 is already in use.**
Stop the other web server, or use the Cloudflare tunnel.

**Docker says the network overlaps with another one.**
Set `PERSONA_NET` in `.env` to the first three numbers of a free private network, such as `172.31.99`.
