#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
umask 077
mkdir -p data/bin
npm --prefix frontend ci --no-audit --no-fund
npm --prefix frontend run build
(cd goapp && go build -buildvcs=false -o ../data/bin/ ./cmd/...)
export RENTAL_DB_PATH="${RENTAL_DB_PATH:-$PWD/data/demo.sqlite3}"
export RENTAL_INTERNAL_TOKEN="${RENTAL_INTERNAL_TOKEN:-$(openssl rand -hex 24)}"
export RENTAL_REPORT_URL="${RENTAL_REPORT_URL:-http://127.0.0.1:8082}"
export RENTAL_TRUST_EDGE=1
pids=()
trap 'if (("${#pids[@]}")); then kill "${pids[@]}" 2>/dev/null || true; wait "${pids[@]}" 2>/dev/null || true; fi' EXIT
trap 'exit 0' INT TERM
data/bin/api & pids+=("$!")
data/bin/reports & pids+=("$!")
data/bin/edge & pids+=("$!")
wait -n "${pids[@]}"
