#!/usr/bin/env bash
# MALIS database backup / restore / verify — for server migrations and updates.
#
# Self-contained: needs only bash + docker, so it can be copied to a server that
# has no checkout of the repo. Works on dev and prod because it talks to the
# Postgres *container* (default name "postgres", as in every compose file) and
# reads POSTGRES_USER / POSTGRES_DB from that container's environment — volume
# names, compose project names and directories don't matter.
#
# Backups are logical dumps (pg_dump custom format): consistent while the DB is
# running and restorable into newer Postgres major versions. Do NOT copy/zip the
# docker volume instead (inconsistent while running, tied to the major version,
# tied to the volume name).
#
# Usage:
#   scripts/db.sh backup  [DIR]            dump to DIR (default ./backups), verify listing, write .sha256 + .meta.txt
#   scripts/db.sh verify  FILE [IMAGE]     restore FILE into a throwaway container (default image: same as the
#                                          running postgres container) and print row counts; touches nothing else
#   scripts/db.sh restore FILE [--yes]     REPLACE the database with FILE (drop + recreate + restore).
#                                          Stop the backend first; refuses while other clients are connected.
#   scripts/db.sh info                     print server version, latest migration and row counts of the live DB
#
# Environment:
#   PG_CONTAINER   name of the postgres container (default: postgres)
set -euo pipefail

PG_CONTAINER="${PG_CONTAINER:-postgres}"

die() { echo "ERROR: $*" >&2; exit 1; }
log() { echo ">> $*" >&2; }

# Row counts + schema state. Tables that don't exist (older schema) show NULL.
COUNTS_SQL="
SELECT 'postgres'      AS what, current_setting('server_version') AS value
UNION ALL SELECT 'latest migration', (SELECT max(id) FROM gorp_migrations)
UNION ALL SELECT 'migrations applied', (SELECT count(*)::text FROM gorp_migrations)
UNION ALL SELECT 'profile',    (SELECT count(*)::text FROM profile)
UNION ALL SELECT 'oidc_identity', (SELECT count(*)::text FROM oidc_identity)
UNION ALL SELECT 'item',       (SELECT count(*)::text FROM item)
UNION ALL SELECT 'purchase',   (SELECT count(*)::text FROM purchase)
UNION ALL SELECT 'handout',    (SELECT count(*)::text FROM handout)
UNION ALL SELECT 'email_queue',(SELECT count(*)::text FROM email_queue);"

require_container() {
  docker inspect -f '{{.State.Running}}' "$1" 2>/dev/null | grep -q true \
    || die "container '$1' is not running (set PG_CONTAINER if it has another name)"
}

# run psql/pg_* inside the container as the configured user
in_pg() { docker exec -i "$PG_CONTAINER" sh -c "$1"; }

sha256_check() {
  local f="$1"
  if [[ -f "$f.sha256" ]]; then
    (cd "$(dirname "$f")" && sha256sum -c --quiet "$(basename "$f").sha256") \
      || die "checksum mismatch for $f — file is corrupt or incomplete"
    log "checksum OK"
  else
    log "no $f.sha256 found — skipping checksum check"
  fi
}

cmd_info() {
  require_container "$PG_CONTAINER"
  in_pg 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -P footer=off -c "'"$COUNTS_SQL"'"'
}

cmd_backup() {
  local dir="${1:-backups}"
  require_container "$PG_CONTAINER"
  mkdir -p "$dir"
  chmod 700 "$dir" 2>/dev/null || true   # dumps contain personal data
  local ts f
  ts="$(date +%Y%m%d-%H%M%S)"
  f="$dir/malis-backup-$ts.dump"

  log "dumping database from container '$PG_CONTAINER' to $f"
  umask 077
  if ! in_pg 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc --no-owner --no-privileges' > "$f"; then
    rm -f "$f"; die "pg_dump failed — partial dump removed"
  fi
  [[ -s "$f" ]] || { rm -f "$f"; die "dump is empty"; }

  log "checking the dump is readable (pg_restore --list)"
  in_pg 'pg_restore --list' < "$f" > /dev/null || { rm -f "$f"; die "dump is not readable"; }

  (cd "$dir" && sha256sum "$(basename "$f")" > "$(basename "$f").sha256")
  {
    echo "file:      $(basename "$f")"
    echo "created:   $(date -Iseconds)"
    echo "host:      $(hostname)"
    echo "container: $PG_CONTAINER ($(docker inspect -f '{{.Config.Image}}' "$PG_CONTAINER"))"
    echo
    in_pg 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -P footer=off -c "'"$COUNTS_SQL"'"'
  } > "$f.meta.txt"

  log "OK: $f ($(du -h "$f" | cut -f1))"
  cat "$f.meta.txt" >&2
  echo "$f"
}

cmd_verify() {
  local f="${1:-}" image="${2:-}"
  [[ -n "$f" ]] || die "usage: db.sh verify FILE [IMAGE]"
  [[ -f "$f" ]] || die "not found: $f"
  sha256_check "$f"
  if [[ -z "$image" ]]; then
    image="$(docker inspect -f '{{.Config.Image}}' "$PG_CONTAINER" 2>/dev/null || true)"
    [[ -n "$image" ]] || image="postgres:14.25-alpine"
  fi

  VERIFY_CONTAINER="malis-verify-$$"
  local name="$VERIFY_CONTAINER"
  log "restoring into throwaway container $name ($image)"
  trap 'docker rm -f "$VERIFY_CONTAINER" >/dev/null 2>&1 || true' EXIT
  docker run -d --rm --name "$name" -e POSTGRES_PASSWORD=verify -e POSTGRES_DB=verify "$image" > /dev/null

  for _ in $(seq 1 60); do
    # pg_isready turns true once during initdb; wait for the final server
    docker exec "$name" sh -c 'pg_isready -U postgres -d verify -h 127.0.0.1' >/dev/null 2>&1 && break
    sleep 1
  done
  docker exec "$name" sh -c 'pg_isready -U postgres -d verify -h 127.0.0.1' >/dev/null 2>&1 \
    || die "throwaway postgres did not start"

  docker exec -i "$name" pg_restore -U postgres -d verify --exit-on-error --single-transaction \
    --no-owner --no-privileges < "$f" || die "RESTORE FAILED — this backup is not usable with $image"

  docker exec "$name" psql -U postgres -d verify -P footer=off -c "$COUNTS_SQL"
  log "VERIFY OK: $f restores cleanly into $image"
}

cmd_restore() {
  local f="${1:-}" yes="${2:-}"
  [[ -n "$f" ]] || die "usage: db.sh restore FILE [--yes]"
  [[ -f "$f" ]] || die "not found: $f"
  require_container "$PG_CONTAINER"
  sha256_check "$f"

  local db
  db="$(in_pg 'printf %s "$POSTGRES_DB"')"

  # Refuse while anything else (the backend!) is connected: it would recreate
  # tables via auto-migrations or keep writing during the restore.
  local others
  others="$(in_pg "psql -U \"\$POSTGRES_USER\" -d postgres -tAc \"SELECT count(*) FROM pg_stat_activity WHERE datname = '$db'\"" | tr -d '[:space:]')"
  if [[ "$others" != "0" ]]; then
    die "$others client(s) connected to '$db'. Stop the backend first, e.g.
    docker compose -f <compose file> stop backend"
  fi

  echo "This REPLACES database '$db' in container '$PG_CONTAINER' with $f." >&2
  echo "Current state:" >&2
  cmd_info >&2 2>/dev/null || echo "  (database has no MALIS schema yet)" >&2
  if [[ "$yes" != "--yes" ]]; then
    read -r -p "Type the database name ($db) to continue: " answer
    [[ "$answer" == "$db" ]] || die "aborted"
  fi

  log "dropping and recreating '$db'"
  in_pg 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d postgres -c "DROP DATABASE IF EXISTS \"$POSTGRES_DB\" WITH (FORCE)" -c "CREATE DATABASE \"$POSTGRES_DB\""'

  log "restoring $f"
  in_pg 'pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --exit-on-error --single-transaction --no-owner --no-privileges' < "$f" \
    || die "restore failed — the database '$db' is now EMPTY. Fix the cause and run restore again (the dump file is untouched)."

  cmd_info
  log "RESTORE OK. Start the backend now; it applies any newer migrations on startup."
}

case "${1:-}" in
  backup)  shift; cmd_backup "$@" ;;
  verify)  shift; cmd_verify "$@" ;;
  restore) shift; cmd_restore "$@" ;;
  info)    shift; cmd_info ;;
  *) sed -n '2,/^set -euo/p' "$0" | sed '$d' | sed 's/^# \{0,1\}//'; exit 1 ;;
esac
