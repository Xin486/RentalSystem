#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
umask 077
db=$(mktemp -d)
printf '%s\n' 'test-only-postgres-pass' >"$db/password"
export PGPASSWORD='test-only-postgres-pass'
initdb -D "$db/pg" --username=rental --pwfile="$db/password" --auth=scram-sha-256 --no-locale --encoding=UTF8 >"$db/init.log" 2>&1 || { cat "$db/init.log"; exit 1; }
pg_ctl -D "$db/pg" -l "$db/pg.log" -o "-h 127.0.0.1 -p 15432 -c unix_socket_directories= -c shared_buffers=24MB" -w start || { cat "$db/pg.log"; exit 1; }
cleanup(){ for pid in "${ap:-}" "${rp:-}" "${ed:-}";do if [[ -n "$pid" ]];then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true;fi;done; pg_ctl -D "$db/pg" -m fast -w stop >/dev/null 2>&1 || true; rm -rf -- "$db"; }
trap cleanup EXIT
export RENTAL_TEST_ADMIN_DSN='postgres://rental:test-only-postgres-pass@127.0.0.1:15432/postgres?sslmode=disable'
(cd goapp && go run ./cmd/testdb)
export RENTAL_TEST_DB_URL='postgres://rental:test-only-postgres-pass@127.0.0.1:15432/flow?sslmode=disable'
export RENTAL_MIGRATE_TEST_DB_URL='postgres://rental:test-only-postgres-pass@127.0.0.1:15432/migration?sslmode=disable'
(cd goapp && go test -timeout=90s -count=1 -v ./...)
mkdir -p "$db/bin"
(cd goapp && go build -buildvcs=false -o "$db/bin/" ./cmd/...)
export RENTAL_ADMIN_PASSWORD='test-only-password' RENTAL_INTERNAL_TOKEN='test-internal-token-more-than-24'
export RENTAL_DATABASE_URL='postgres://rental:test-only-postgres-pass@127.0.0.1:15432/web?sslmode=disable'
export RENTAL_REPORT_DATABASE_URL="$RENTAL_DATABASE_URL" RENTAL_REPORT_URL='http://127.0.0.1:18082' RENTAL_REPORT_ADDR='127.0.0.1:18082' RENTAL_API_ADDR='127.0.0.1:18081'
export RENTAL_WEB_ADDR='127.0.0.1:18000' RENTAL_API_URL='http://127.0.0.1:18081'
"$db/bin/api" >"$db/api.log" 2>&1 & ap=$!
"$db/bin/reports" >"$db/reports.log" 2>&1 & rp=$!
"$db/bin/edge" >"$db/edge.log" 2>&1 & ed=$!
for _ in {1..40}; do if curl -fsS http://127.0.0.1:18000/api/health 2>/dev/null; then break; fi; sleep .3; done
echo
curl -fsS http://127.0.0.1:18082/healthz
echo
node frontend/tests/browser.cjs || { tail -25 "$db/api.log"; cat "$db/reports.log"; exit 1; }

node tests/load-smoke.mjs
