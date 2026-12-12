# Backup, Migration & Updates

Everything goes through `scripts/db.sh` (needs only bash + docker). It talks to the Postgres container (`postgres`,
override with `PG_CONTAINER=…`) and reads user/database from its environment,
so it works the same on dev and prod and doesn't care about volume or compose
project names. If a server has no checkout of the repo, just copy the script.

| Command | What it does |
|---|---|
| `scripts/db.sh backup` | `pg_dump -Fc` of the live DB → `backups/malis-backup-<ts>.dump` + `.sha256` + `.meta.txt` (version, latest migration, row counts). Safe while running. |
| `scripts/db.sh verify FILE [IMAGE]` | Restores the dump into a throwaway container and prints row counts. Touches nothing else. |
| `scripts/db.sh restore FILE` | **Replaces** the DB: drop + recreate + restore in one transaction. Refuses while the backend is connected. |
| `scripts/db.sh info` | Version, latest migration and row counts of the live DB. |

Dumps contain personal data: keep `backups/` private (the script creates it
with mode 700) and delete dumps you no longer need.

> **Don't zip/copy the docker volume.** A copy of a running data directory is
> inconsistent, only works with the same Postgres major version, and depends on
> the compose volume name. Also don't use `docker exec -t … pg_dumpall` — `-t`
> allocates a TTY that rewrites line endings and corrupts the dump.

## Updating the app on the same server

The backend runs DB migrations automatically on startup, and some are
irreversible — so take a backup before every update:

```bash
scripts/db.sh backup                         # note the file name it prints
docker compose pull && docker compose up -d
scripts/db.sh info                           # latest migration should have moved on
```

Rollback (bad release): stop the backend, `scripts/db.sh restore <that dump>`,
start the previous image tag.

## Moving to a new server

```bash
# old server — maintenance window starts
docker compose stop backend frontend
scripts/db.sh backup
scripts/db.sh verify backups/malis-backup-XXXX.dump
scp backups/malis-backup-XXXX.dump* newserver:MALIS/backups/

# new server — compose file + enviroments/*.env (secrets!) copied over
docker compose up -d postgres          # only the database
scripts/db.sh restore backups/malis-backup-XXXX.dump
docker compose up -d                   # backend applies newer migrations
scripts/db.sh info                           # compare with the .meta.txt of the dump
```

Then check `/health/dbalive`, log in, open an order, switch DNS / reverse proxy
and TLS. Keep the old server stopped but intact for a few days as fallback.

## Postgres major upgrade (e.g. 14 → 17)

```bash
scripts/db.sh backup
scripts/db.sh verify backups/malis-backup-XXXX.dump postgres:17-alpine
docker compose down
# in the compose file: image postgres:17-alpine AND a NEW volume name,
# e.g. db_volume_pg17 (the old volume stays untouched as rollback)
docker compose up -d postgres
scripts/db.sh restore backups/malis-backup-XXXX.dump
docker compose up -d
```

Rollback: switch image tag and volume back. Remove the old volume only after a
few weeks.
