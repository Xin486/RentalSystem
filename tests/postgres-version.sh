#!/usr/bin/env bash
# Isolated real PostgreSQL 15/18 startup checks; never point at production PGDATA.
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
umask 077
: "${RENTAL_VERSION_TEST_OLD_PG:?Set PostgreSQL 15 tools directory}"
: "${RENTAL_VERSION_TEST_PG:?Set supported PostgreSQL tools directory}"
: "${RENTAL_VERSION_TEST_API:?Set built Go API binary}"
old=$(realpath -e -- "$RENTAL_VERSION_TEST_OLD_PG")
pg=$(realpath -e -- "$RENTAL_VERSION_TEST_PG")
api=$(realpath -e -- "$RENTAL_VERSION_TEST_API")
work=$(mktemp -d)
export PGPASSWORD=test-only-version-password
port=${RENTAL_VERSION_TEST_PORT:-15750}
run_pg(){ local tools=$1 tool=$2; shift 2; LD_LIBRARY_PATH="$tools/lib" "$tools/bin/$tool" "$@"; }
cleanup(){
 run_pg "$old" pg_ctl -D "$work/old/pgdata" -m fast -w stop >/dev/null 2>&1 || true
 rm -rf -- "$work"
}
trap cleanup EXIT
printf '%s\n' "$PGPASSWORD" >"$work/pw"
mkdir -p "$work/old" "$work/fresh"
run_pg "$old" initdb -D "$work/old/pgdata" --username=rental --pwfile="$work/pw" --auth=scram-sha-256 --no-locale --encoding=UTF8 >"$work/old-init.log" 2>&1
[[ "$(cat "$work/old/pgdata/PG_VERSION")" == 15 ]]
run_pg "$old" pg_ctl -D "$work/old/pgdata" -l "$work/old.log" -o "-h 127.0.0.1 -p $port -c unix_socket_directories= -c shared_buffers=24MB" -w start
dsn="postgres://rental:$PGPASSWORD@127.0.0.1:$port/postgres?sslmode=disable"
(cd goapp && RENTAL_VERSION_TEST_OLD_DSN="$dsn" RENTAL_VERSION_TEST_API="$api" go test -count=1 -v ./internal/rental -run '^TestUnsupportedPostgresLeavesSchemaUntouched$')
run_pg "$old" pg_ctl -D "$work/old/pgdata" -m fast -w stop
touch "$work/old/legacy-copy-complete"
ln -s "$pg" "$work/old/postgres"
before=$(sha256sum "$work/old/pgdata/PG_VERSION" "$work/old/pgdata/global/pg_control")
refuse(){
 local root=$1 message=$2
 if RENTAL_NATIVE_ROOT="$root" bash deploy/cloud-native.sh >"$work/launcher.log" 2>&1; then
  echo 'Unexpected native startup' >&2; exit 1
 fi
 grep -Fq "$message" "$work/launcher.log" || { cat "$work/launcher.log"; exit 1; }
 test ! -e "$root/credentials.env"
 test ! -e "$root/pgdata/postmaster.pid"
}
refuse "$work/old" 'PostgreSQL major version mismatch: data=15'
[[ "$before" == "$(sha256sum "$work/old/pgdata/PG_VERSION" "$work/old/pgdata/global/pg_control")" ]]
rm "$work/old/postgres"; ln -s "$old" "$work/old/postgres"
refuse "$work/old" 'PostgreSQL 16 or newer is required (binary major 15)'
[[ "$before" == "$(sha256sum "$work/old/pgdata/PG_VERSION" "$work/old/pgdata/global/pg_control")" ]]
# Fresh layout with valid legacy snapshot but mixed executable tools;
# the fake executable returns a version only; no database process can start.
mkdir -p "$work/fresh/postgres/bin"
ln -s "$pg/lib" "$work/fresh/postgres/lib"
ln -s "$pg/bin/postgres" "$work/fresh/postgres/bin/postgres"
printf '#!/bin/sh\n[ "$1" = --version ] || exit 99\nprintf "pg_ctl (PostgreSQL) 15.20\\n"\n' >"$work/fresh/postgres/bin/pg_ctl"
chmod +x "$work/fresh/postgres/bin/pg_ctl"
printf dummy >"$work/legacy.sqlite3"
RENTAL_LEGACY_SNAPSHOT="$work/legacy.sqlite3" refuse "$work/fresh" 'PostgreSQL tool major version mismatch'
test ! -e "$work/fresh/pgdata"
mkdir -p "$work/unknown/pgdata"
ln -s "$pg" "$work/unknown/postgres"
touch "$work/unknown/pgdata/original"
RENTAL_LEGACY_SNAPSHOT="$work/legacy.sqlite3" refuse "$work/unknown" 'Existing PostgreSQL directory has no PG_VERSION'
test -e "$work/unknown/pgdata/original"
mkdir -p "$work/invalid/pgdata/global"
printf 'invalid\n' >"$work/invalid/pgdata/PG_VERSION"
printf original >"$work/invalid/pgdata/global/pg_control"
touch "$work/invalid/legacy-copy-complete"
ln -s "$pg" "$work/invalid/postgres"
refuse "$work/invalid" 'Invalid or unsupported PG_VERSION'
[[ "$(cat "$work/invalid/pgdata/global/pg_control")" == original ]]
# A supported, correctly matched physical data directory passes the version
# check; a separate missing-credential guard still prevents starting it.
mkdir -p "$work/matched/bin"
ln -s "$pg" "$work/matched/postgres"
run_pg "$pg" initdb -D "$work/matched/pgdata" --username=rental --pwfile="$work/pw" --auth=scram-sha-256 --no-locale --encoding=UTF8 >"$work/new-init.log" 2>&1
touch "$work/matched/legacy-copy-complete"
for tool in api reports edge; do printf '#!/bin/sh\nexit 99\n' >"$work/matched/bin/$tool"; chmod +x "$work/matched/bin/$tool"; done
refuse "$work/matched" 'Existing data but missing credentials'
echo 'PASS: real PostgreSQL 15 API refusal before schema mutation; native mismatch, old engine, mixed tools and matched engine guards.'
