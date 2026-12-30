#!/usr/bin/env bash
# Launch private PostgreSQL and Go services from verified local binaries; no Python.
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
umask 077
: "${RENTAL_NATIVE_ROOT:?Set the private runtime directory}"
root="$(realpath -m -- "$RENTAL_NATIVE_ROOT")"
bin="$root/bin"
pg="$root/postgres"
data="$root/pgdata"
mkdir -p "$root"
exec 8>"$root/stack.lock"
flock -n 8 || { echo 'Stack already running.' >&2; exit 1; }
if [[ -e "$root/legacy-copy-complete" || -e "$root/deployed-commit" ]] &&
   [[ ! -s "$data/PG_VERSION" || ! -s "$data/global/pg_control" ]]; then
  echo 'Existing deployment is missing PostgreSQL data; restore a verified backup before starting. Nothing was initialized.' >&2
  exit 1
fi
if [[ -e "$data/PG_VERSION" && ! -s "$data/global/pg_control" ]]; then
  echo 'PostgreSQL data is incomplete; refusing to start.' >&2
  exit 1
fi
if [[ ! -e "$root/legacy-copy-complete" ]]; then
  : "${RENTAL_LEGACY_SNAPSHOT:?First deployment requires an explicit legacy snapshot}"
  [[ -s "$RENTAL_LEGACY_SNAPSHOT" && -f "$RENTAL_LEGACY_SNAPSHOT" && -r "$RENTAL_LEGACY_SNAPSHOT" ]] ||
    { echo 'Legacy snapshot is missing or unreadable; nothing was initialized.' >&2; exit 1; }
fi
# Refuse unsupported engines or mismatched physical data before creating
# credentials, invoking initdb, or starting PostgreSQL. No automatic upgrade.
export LD_LIBRARY_PATH="$pg/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
postgres_major() {
  local tool="$1" version pattern='^([a-z_]+) \(PostgreSQL\) ([1-9][0-9]{0,2})(\.[0-9]+)*([[:space:]].*)?$'
  [[ -x "$pg/bin/$tool" ]] &&
    version=$(LC_ALL=C "$pg/bin/$tool" --version) &&
    [[ "$version" =~ $pattern && "${BASH_REMATCH[1]}" == "$tool" ]] ||
    { echo "Cannot verify PostgreSQL $tool version; refusing to start." >&2; return 1; }
  printf '%s\n' "${BASH_REMATCH[2]}"
}
major=$(postgres_major postgres)
if (( major < 16 )); then
  echo "PostgreSQL 16 or newer is required (binary major $major); nothing was initialized or started." >&2
  exit 1
fi
if [[ -e "$data/PG_VERSION" ]]; then
  data_major=$(cat -- "$data/PG_VERSION")
  if [[ ! "$data_major" =~ ^[1-9][0-9]{0,2}$ ]]; then
    echo 'Invalid or unsupported PG_VERSION; verify the original data directory before starting.' >&2
    exit 1
  fi
  if [[ "$major" != "$data_major" ]]; then
    echo "PostgreSQL major version mismatch: data=$data_major binary=$major; use matching tools and a separately verified migration." >&2
    exit 1
  fi
elif [[ -d "$data" ]]; then
  if ! first_entry=$(find "$data" -mindepth 1 -maxdepth 1 -print -quit) || [[ -n "$first_entry" ]]; then
    echo 'Existing PostgreSQL directory has no PG_VERSION or cannot be inspected; refusing to initialize.' >&2
    exit 1
  fi
fi
for tool in pg_ctl initdb; do
  tool_major=$(postgres_major "$tool")
  if [[ "$major" != "$tool_major" ]]; then
    echo "PostgreSQL tool major version mismatch: postgres=$major $tool=$tool_major; refusing to start." >&2
    exit 1
  fi
done
test -x "$bin/api"
test -x "$bin/reports"
test -x "$bin/edge"
test -s frontend/dist/index.html
pgport="${RENTAL_PG_PORT:-18765}"
privateenv="$root/credentials.env"
if [[ ! -f "$privateenv" ]]; then
  if [[ -e "$data/PG_VERSION" ]]; then echo 'Existing data but missing credentials; not replacing them.' >&2; exit 1; fi
  { printf 'DB_SECRET=%s\n' "$(openssl rand -hex 24)"; printf 'REPORT_SECRET=%s\n' "$(openssl rand -hex 24)"; printf 'API_SECRET=%s\n' "$(openssl rand -hex 24)"; } >"$privateenv"
fi
source "$privateenv"
if [[ ! -e "$data/PG_VERSION" ]]; then
  printf '%s\n' "$DB_SECRET" >"$root/init.pass"
  "$pg/bin/initdb" -D "$data" --username=rental --pwfile="$root/init.pass" --auth=scram-sha-256 --no-locale --encoding=UTF8 >"$root/init.log" 2>&1
  rm -f "$root/init.pass"
fi
cleanup(){
  for pid in "${edge_pid:-}" "${report_pid:-}" "${api_pid:-}";do [[ -z "$pid" ]] || kill "$pid" 2>/dev/null || true;done
  for pid in "${edge_pid:-}" "${report_pid:-}" "${api_pid:-}";do [[ -z "$pid" ]] || wait "$pid" 2>/dev/null || true;done
  "$pg/bin/pg_ctl" -D "$data" -m fast -w stop >/dev/null 2>&1 || true
}
trap cleanup EXIT
trap 'exit 0' INT TERM
"$pg/bin/pg_ctl" -D "$data" -l "$root/postgres.log" -o "-h 127.0.0.1 -p $pgport -c unix_socket_directories= -c shared_buffers=32MB" -w start
export RENTAL_DATABASE_URL="postgres://rental:$DB_SECRET@127.0.0.1:$pgport/postgres?sslmode=disable"
export RENTAL_REPORT_DATABASE_URL="postgres://rental_report:$REPORT_SECRET@127.0.0.1:$pgport/postgres?sslmode=disable"
export RENTAL_INTERNAL_TOKEN="$API_SECRET" RENTAL_REPORT_DB_PASSWORD="$REPORT_SECRET"
export RENTAL_API_ADDR="127.0.0.1:18761" RENTAL_REPORT_ADDR="127.0.0.1:18762" RENTAL_REPORT_URL="http://127.0.0.1:18762" RENTAL_API_URL="http://127.0.0.1:18761" RENTAL_WEB_ADDR="127.0.0.1:8765" RENTAL_TRUST_EDGE=1
if [[ ! -e "$root/legacy-copy-complete" ]]; then
  "$bin/migrate" --sqlite-backup "$RENTAL_LEGACY_SNAPSHOT" >"$root/migrated-counts.json"
  touch "$root/legacy-copy-complete"
fi
"$bin/cloudgrant"
"$bin/api" >"$root/api.log" 2>&1 & api_pid=$!
"$bin/reports" >"$root/reports.log" 2>&1 & report_pid=$!
"$bin/edge" >"$root/frontend.log" 2>&1 & edge_pid=$!
READY=0
for _ in {1..35};do
 if curl -fsS http://127.0.0.1:8765/api/health >"$root/health.tmp" 2>/dev/null &&
    printf 'header = "X-Internal-Token: %s"\n' "$API_SECRET" | curl -fsS -K - http://127.0.0.1:18762/internal/stats >/dev/null 2>&1 &&
    curl -fsS http://127.0.0.1:8765/ | grep -q RentalSystem; then READY=1;break;fi
 sleep .3
done
if [[ "$READY" != 1 ]]; then echo 'New stack failed readiness; rollback snapshot unchanged.' >&2;exit 1;fi
echo "RentalSystem Go + PostgreSQL started at private loopback."
while true;do
 if curl -fsS http://127.0.0.1:8765/api/health >"$root/health.tmp" 2>/dev/null &&
    curl -fsS http://127.0.0.1:18762/healthz >/dev/null 2>&1;then
  mv -f "$root/health.tmp" "$root/health.json"
  date -u +%FT%TZ >"$root/checked-at"
 fi
 kill -0 "$api_pid" "$report_pid" "$edge_pid" || exit 1
 sleep 5
done
