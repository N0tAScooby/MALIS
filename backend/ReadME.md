# Backend

Go service (chi router, sqlc, PostgreSQL). The easiest way to run it is the
`docker-compose.yml` in the repository root, which also starts the database, a
local OpenID Connect provider and a mail catcher.

| Folder | Content |
|---|---|
| `api/` | HTTP handlers and services, one folder per domain |
| `sqlc/` | schema and queries; `sqlc generate` (run in this folder) writes the Go code |
| `migrations/` | SQL migrations, applied automatically on startup ([sql-migrate](https://github.com/rubenv/sql-migrate)) |
| `utils/` | OIDC sessions, mail queue, PDF generation, branding, logging |
| `enviroments/` | settings of the local development setup |

## Tests

The tests read the same settings as the server. From the repository root:

    docker run --rm -v "$PWD/backend:/src:ro" -w /src \
      --env-file backend/enviroments/database.env \
      --env-file backend/enviroments/server.env \
      --env-file backend/enviroments/smtpmail.env \
      --env-file backend/enviroments/oidc.env \
      golang:1.27 go test ./...

## API documentation

With `SERVER_DEBUG=true` (the development default) the Swagger UI is on
<http://localhost:8080/swagger/index.html>. Regenerate it with
`swag i --pd` in `backend/`. Keep `SERVER_DEBUG=false` in production.

## Mail

In development all mail is caught by MailHog: <http://localhost:8025>.
