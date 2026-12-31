# Security

## Report a vulnerability

Please do not open a public issue. Use GitHub's private reporting: on the repository page, open **Security**, then **Report a vulnerability**, or go straight to [the report form](https://github.com/CaioSilveira63/persona/security/advisories/new).

Say which version you run (`persona version`, or `docker compose exec persona /persona version`), how it is exposed, and how to reproduce the problem. Leave out real passwords, tokens and notes.

## How Persona protects your data

**Access**
- There is one user and no default password. The first visit creates it, and only with the setup link, whose random code is shown to whoever runs the server. It works once.
- Without signing in, only the health check, the sign-in pages and the static files of the web page answer. They hold no user data.
- The password is stored as an argon2id hash. It must have 12 to 256 characters.
- After 5 failed logins, an address is locked for 15 minutes, and longer each time it happens again. After 40 failures from all addresses within 15 minutes, new logins are locked for 15 minutes, except from addresses that signed in since the server started.
- Each app, CLI and browser has its own random token, stored as a hash, which you can revoke. Connections expire; see [Maintain](docs/maintain.md#revoke-a-connection).
- Apps sign in with OAuth and PKCE. Their access tokens last one hour and work only on `/mcp`.

**Secrets**
- Vault values are encrypted with AES-256-GCM. The key is not in the database. The installer keeps it in a file next to it, readable only by you.
- Persona refuses to save a file containing a vault value of 8 characters or more, and removes such values from the history.
- Backups are encrypted whole and open only with the password the account had when they were made. They hold the vault values, so that password protects them too.
- Each read of a value is recorded in the database, with the name of the connection. There is no screen for this record yet.
- Logs contain no file names, request bodies or tokens.

**Server**
- Stored files are served only after signing in. The browser shows only images and PDFs, recognized by their content; anything else, such as HTML, is a download.
- Commands from assistants are interpreted by Persona. They never reach a shell or the files of the host.
- Installed on your computer, Persona runs as your user and answers only on that computer.
- The container runs without root, with a read-only file system and no Linux capabilities.
- By default only the same machine can connect. The Caddy and Cloudflare setups accept requests only through the proxy.

## Limits to know

- **A connection has full access.** There are no permission levels. Any connected assistant can read, change and delete every file, and read and replace every vault value. Connect only what you trust, and disconnect what you no longer use. Reading a vault value counts as reading, so an app that approves read-only tools by itself will not ask you first.
- **Providers see what their assistants read.** Notes and vault values an assistant reads go to the company that runs its model. `persona run` gives a secret to a program without showing it in the chat, but an assistant that can run commands could still print it.
- **Assistants can be misled.** Text on a web page or in a file may trick an assistant into misusing its access. Persona cannot tell such a request from yours.
- **Notes are not encrypted.** Only vault values are. Descriptions in the vault, notes and history are readable by anyone who gets the database, and so are stored files by anyone who gets their folder. Use disk encryption if you need it.
- **Whoever controls the server controls Persona.** They can read the vault key and set a new password.
- **The global lockout can be abused.** Someone who keeps failing logins from many addresses can delay new logins. Existing connections and signed-in browsers keep working. See [Lockouts](docs/maintain.md#lockouts).
- **There is no second factor.** Use a long password that you use nowhere else.
- **With a tunnel, Cloudflare handles the traffic.** HTTPS ends at Cloudflare, which can technically see the content.
