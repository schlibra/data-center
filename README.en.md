[中文](README.md) | [English](README.en.md)

# Data-Center

A full-stack data-center management service: Go/Gin backend + Vue 3 / Vuetify frontend. The frontend bundle and i18n resources are embedded into a single binary via `go:embed` at build time. It can be installed as a system service and self-update via GitHub Releases.

## Modules

| Module | Description |
| --- | --- |
| User | Login / registration (passwords encrypted with RSA), JWT authentication, user center, API Key management |
| AutoLogin | Auto-login link generation (encrypted credentials), works with the `public/data-center-script.user.js` userscript to fill and submit login forms on supported sites (1Panel, v2rayA, Qinglong, OpenList, etc.); admins manage site configurations |
| Frp | Token management, port rule management, client / proxy query, frpc config generation; frps Webhook callbacks (Login / NewProxy) validate token and port rules; admin Frp management (tokens / rules / clients / proxies) |
| Mail | Domain management, mailbox list, mail management (mailbox records stored via Teable API, messages fetched via POP3), with one-click copy of the selected mailbox address |
| Outlook | Mailbox group (domain) management, mailbox list, mail management (mailbox records stored via Teable API, messages fetched via Microsoft Graph API), with one-click copy of the selected mailbox address |
| OpenVPN | User management, IP group management, client management (integrates iKuai API) |
| PVE | Node management, QEMU / LXC management (status, start / stop / reboot, etc.) |
| Admin | User / group / permission management, system settings (site name, registration confirmation, etc.), version check and upgrade |
| Developer | View / copy API Key and Token, clear PWA cache, clear local data |
| General | Config retrieval (`site.name`, etc.), feature switches (below), zh/en i18n, Swagger API docs (`/swagger`) |

Menu visibility is controlled by `settings` keys `frp.enable`, `openvpn.enable`, `mail.enable`, `outlook.enable`, `proxmox.enable`, `autologin.enable` (non-zero enables the module).

## Tech Stack

- **Backend**: Go 1.26+, Gin, Cobra, go-resty, golang-jwt, go-sql-driver (MySQL), go-redis, kardianos/service, swaggo
- **Frontend**: Vue 3, Vite 8 (Rolldown), Vuetify 4 (Material Design, MDI icons), Pinia 4 (with persistence), vue-router, axios, jsencrypt, vite-plugin-pwa
- **Storage**: MySQL (business data), Redis (cache and temporary keys for login/registration)

## Directory Structure

```
cmd/            CLI commands (cobra): run / init / db / service / download / version / test
internal/
  handler/      HTTP handlers
  service/      Business logic
  repository/   Database access
  models/       Data models and request/response structs
  router/       Route registration
  server/       Gin server startup, middlewares, static assets and Swagger
pkg/            Shared utilities (config loading, JWT, response wrapping, etc.)
src/            Vue frontend source (api / components / stores / views / utils / styles)
public/         Static assets and browser userscript (data-center-script.user.js)
i18n/           Language packs (en.yaml / zh.yaml, embedded into the binary)
config/         Configuration directory
main.go         Entry point (embeds the dist frontend bundle and i18n)
Makefile        Multi-platform build script
```

## Configuration

The runtime reads `config/config.yaml` from the working directory (see `config/example-config.yaml`; **credentials and keys in examples are placeholders — change them before deployment**):

```yaml
mysql:
  host: 127.0.0.1
  port: 3306
  user: root
  pass: 123456
  name: root
server:
  host: 0.0.0.0
  port: 49180
  debug: false
  ssl:
    enable: false
    port: 443
    cert: ""
    key: ""
jwt:
  key: <signing key>
  issuer: data-center
redis:
  host: 127.0.0.1
  port: 6379
  pass: redispass
  index: 0
frps-web:            # frps Web API (client / proxy query, clear offline proxies)
  host: 127.0.0.1
  port: 7500
  token: <frps-web token>
frps:                # frps server address used when generating frpc configs (serverAddr / serverPort)
  host: 127.0.0.1
  port: 7000
teable:              # Teable API (mailbox records for Mail / Outlook)
  address: https://<teable>
  key: <teable api key>
ikuai:               # iKuai API used by the OpenVPN module
  address: https://<ikuai>
  key: <ikuai api key>
  verify-tls: false  # verify TLS certificates when true (default false, compatible with self-signed certs)
pve:                 # PVE API
  address: https://<pve>
  id: <api id@pve!tokenname>
  token: <api token>
  verify-tls: false  # verify TLS certificates when true (default false, compatible with self-signed certs)
```

## Build

Prerequisites: Go, Node.js (^22.18.0 || >=24.12.0), Yarn; optional `swag` and `upx`.

```sh
make prepare      # create build dir, yarn install && yarn build, swag init to generate docs
make all          # clean + prepare + build binaries for all linux/windows/darwin platforms (upx-compressed)
make linux        # build Linux only (amd64/386/arm64/arm)
make darwin       # build macOS only (incl. universal)
make windows      # build Windows only
```

Output goes to `build/`. Note: `main.go` embeds the frontend bundle via `//go:embed dist`, so the **frontend must be built first** (`yarn build` produces `dist/`), and `docs/` must be generated by `swag init` before the Go build succeeds.

Frontend development:

```sh
yarn dev          # start the Vite dev server (/api proxies to 127.0.0.1:49180)
yarn build        # build the frontend to dist/ (rebuild the Go binary afterwards to embed the new bundle)
```

## Run

```sh
make run                      # dev mode: yarn dev + go run . run (frontend proxies /api → 127.0.0.1:49180)
./data-center run             # start the server directly
./data-center init            # initialize the database and create the default admin user (random password is printed; writes install.lock to prevent re-init)
./data-center db create <table|all>   # create tables (user/permission/group/frp-rule/frp-token/mail-domain/outlook-domain/settings/auto-login)
./data-center db drop <table|all>     # drop tables
./data-center service <install|uninstall|start|stop>   # install/manage the system service
./data-center download        # download the latest release from GitHub Releases for self-update
./data-center version         # show version info
```

API docs: visit `http://<host>:<port>/swagger` after startup.

## Authentication

Login/registration endpoints first issue an RSA public key; the frontend encrypts the password with jsencrypt before submitting. Except for login/registration, all APIs require an `Authorization: Bearer <token>` header; admin features additionally check the admin role and permissions. frps Webhook callbacks (Login / NewProxy) validate the token via `metadatas.token` configured on frpc.

## Repository

<https://github.com/schlibra/data-center>
