<div align="center">

# MALIS

[Deutsch](README.md) · **English** · [Español](README.es.md)

**MedizinArtikelLagerungsInventurSystem**:
a self-hosted warehouse and ordering system for volunteer organisations.

Members order what they need, the warehouse team hands it out, and stock,
invoices and notifications follow.

### [▶ Try the live demo](https://n0tascooby.github.io/MALIS/?lang=en)

*Runs entirely in your browser with fictional data. No account needed. Switch
between administrator, warehouse team and member at the bottom right.*

![Angular](https://img.shields.io/badge/Angular-22-DD0031?logo=angular&logoColor=white)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-14-4169E1?logo=postgresql&logoColor=white)
![OpenID Connect](https://img.shields.io/badge/Login-OpenID%20Connect-F78C40?logo=openid&logoColor=white)
![License](https://img.shields.io/badge/License-GPL--3.0-blue)

<img src="docs/screenshots/orders.png" alt="Order overview" width="850">

</div>

> MALIS is German by default. An English translation is included, see
> [languages](languages/README.md).

## Features

- **Ordering** in two categories (for example medical supplies and clothing),
  with a shopping cart that works on phones and desktops
- **Hand-outs**, complete or partial, with a history per order
- **Inventory** with target stock levels, prices and a printable stocktaking list
- **Write-offs** for expired material
- **Invoices and pick lists** as PDF, invoices also by e-mail
- **Cost centres** to charge orders to
- **Roles** for members, warehouse staff and administrators
- **E-mail queue** with retries and a weekly reminder about open orders
- **Your own branding**: name, texts, categories, colour and logos, without a rebuild

## Screenshots

| Order details and hand-out | Inventory |
|---|---|
| <img src="docs/screenshots/order-details.png" alt="Order details"> | <img src="docs/screenshots/inventory.png" alt="Inventory"> |

| New order | Login |
|---|---|
| <img src="docs/screenshots/new-order.png" alt="New order"> | <img src="docs/screenshots/login.png" alt="Login"> |

<div align="center">
<img src="docs/screenshots/mobile-orders.png" alt="Order overview on a phone" width="280">
</div>

## Architecture

```mermaid
flowchart LR
    B[Browser] --> P[Reverse proxy]
    P -->|static files| F[Angular app<br>nginx]
    P -->|/api, /auth| G[Go backend]
    G --> D[(PostgreSQL)]
    G -->|SMTP| M[Mail server]
    G <-->|OpenID Connect| I[Identity provider]
```

## Run it locally

You need Docker with Compose and, for the frontend, Node 24.

```bash
docker compose up --build           # backend, PostgreSQL, dex (login), MailHog
cd frontend && npm ci && npm start  # in a second terminal
```

Open <http://localhost:4200> and sign in as `admin@malis.local` with the
password `admin`. Complete your profile, then load sample data:

```bash
docker exec -i postgres psql -U postgres -d MALIS < backend/scripts/seed-dev.sql
```

| Service | Address |
|---|---|
| App | <http://localhost:4200> |
| API documentation | <http://localhost:8080/swagger/index.html> |
| Caught e-mails (MailHog) | <http://localhost:8025> |

The development setup in [docker-compose.yml](docker-compose.yml) uses fixed
passwords and a throwaway login provider. **Do not use it in production.**

## Deploy

Every push to `main` publishes two images to the GitHub Container Registry:

    ghcr.io/n0tascooby/malis/backend
    ghcr.io/n0tascooby/malis/frontend

1. Copy the [deploy/](deploy/) folder to your server.
2. Copy each `enviroments/*.env.example` to `*.env` and fill it in. Any OpenID
   Connect provider works.
3. Copy `.env.example` to `.env`.
4. `docker compose up -d`, behind a reverse proxy with TLS (details at the top of
   [deploy/docker-compose.yml](deploy/docker-compose.yml)).

For backups, updates and server moves see [docs/operations.md](docs/operations.md).

## Branding

Names, texts, order categories, address and colours are `BRAND_*` environment
variables ([example](deploy/enviroments/branding.env.example)); logos go into
[branding/](branding/README.md). For English or your own wording add a
`strings.json` there ([languages](languages/README.md)).

## Project layout

| Folder | Content |
|---|---|
| [backend/](backend/ReadME.md) | Go API, database migrations, PDF and mail |
| [frontend/](frontend/ReadME.md) | Angular app and the static demo |
| [deploy/](deploy/) | production example |
| [scripts/](scripts/) | database backup and restore |

## License

[GNU General Public License v3.0](LICENSE)
