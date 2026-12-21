#!/usr/bin/env bash
# Use preinstalled PostgreSQL binaries, the Go API, and synthetic data only.
set -euo pipefail
umask 077
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
: "${RENTAL_BACKUP_TEST_PG:?Set the PostgreSQL tool directory containing bin/}"
: "${RENTAL_BACKUP_TEST_API:?Set the absolute Go API binary path}"
pg=$(realpath -e -- "$RENTAL_BACKUP_TEST_PG")
api=$(realpath -e -- "$RENTAL_BACKUP_TEST_API")
export LD_LIBRARY_PATH="$pg/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
work=$(mktemp -d)
export RENTAL_NATIVE_ROOT="$work/native"
root="$RENTAL_NATIVE_ROOT"
restore="$work/restored"
mkdir -p "$root" "$restore"
ln -s "$pg" "$root/postgres"
api_pid=
stop_api(){
  if [[ -n "$api_pid" ]]; then kill "$api_pid" 2>/dev/null || true; wait "$api_pid" 2>/dev/null || true; api_pid=; fi
}
cleanup(){
  stop_api
  for d in "$root/pgdata" "$restore/pgdata"; do
    if [[ -f "$d/PG_VERSION" ]]; then "$pg/bin/pg_ctl" -D "$d" -m fast -w stop >/dev/null 2>&1 || true; fi
  done
  rm -rf -- "$work"
}
trap cleanup EXIT
verify_start_refuses(){
  local path="$1" marker="$2"
  if RENTAL_NATIVE_ROOT="$path" bash deploy/cloud-native.sh >"$work/refusal.out" 2>"$work/refusal.err"; then
    echo "Startup unexpectedly allowed: $marker" >&2; exit 1
  fi
  grep -Fq "$marker" "$work/refusal.err"
  test ! -e "$path/credentials.env"
  test ! -e "$path/pgdata/global/pg_control"
}
unset RENTAL_LEGACY_SNAPSHOT RENTAL_BACKUP_DIR RENTAL_BACKUP_MOUNT RENTAL_BACKUP_SOURCE
mkdir -p "$work/missing" "$work/partial/pgdata" "$work/unmigrated/pgdata"
touch "$work/missing/legacy-copy-complete" "$work/partial/deployed-commit"
printf '18\n' >"$work/partial/pgdata/PG_VERSION"
printf '18\n' >"$work/unmigrated/pgdata/PG_VERSION"
verify_start_refuses "$work/missing" 'Existing deployment is missing PostgreSQL data'
test ! -e "$work/missing/pgdata"
verify_start_refuses "$work/partial" 'Existing deployment is missing PostgreSQL data'
verify_start_refuses "$work/unmigrated" 'PostgreSQL data is incomplete'
verify_start_refuses "$work/fresh" 'First deployment requires an explicit legacy snapshot'
RENTAL_LEGACY_SNAPSHOT="$work/absent.snapshot" verify_start_refuses "$work/fresh" 'Legacy snapshot is missing or unreadable'
test ! -e "$work/fresh/pgdata"
pgport=${RENTAL_BACKUP_TEST_PG_PORT:-15749}
apiport=${RENTAL_BACKUP_TEST_API_PORT:-18149}
start_pg(){
  "$pg/bin/pg_ctl" -D "$1" -l "$work/postgres.log" -o "-h 127.0.0.1 -p $pgport -c unix_socket_directories= -c shared_buffers=24MB" -w start
}
password=test-only-backup-password
printf '%s\n' "$password" >"$work/pw"
printf '%s\n' 'not part of the PostgreSQL backup' >"$root/credentials.env"
"$pg/bin/initdb" -D "$root/pgdata" --username=rental --pwfile="$work/pw" --auth=scram-sha-256 --no-locale --encoding=UTF8 >"$work/init.log" 2>&1
start_pg "$root/pgdata"
start_api(){
  RENTAL_DATABASE_URL="postgres://rental:$password@127.0.0.1:$pgport/postgres?sslmode=disable" \
    RENTAL_ADMIN_PASSWORD="$password" RENTAL_API_ADDR="127.0.0.1:$apiport" "$api" >"$work/api.log" 2>&1 & api_pid=$!
  for _ in {1..40}; do
    if curl -fsS "$url/api/health" >/dev/null 2>&1; then return; fi
    kill -0 "$api_pid" || break
    sleep .2
  done
  return 1
}
refuse(){
  if bash deploy/cloud-backup.sh >"$work/refusal.out" 2>"$work/refusal.err"; then
    echo "Backup unexpectedly allowed: $1" >&2; exit 1
  fi
  grep -Fq "$1" "$work/refusal.err"
  test ! -s "$work/refusal.out"
}
refuse 'PostgreSQL is running'
url="http://127.0.0.1:$apiport"
start_api
token=$(curl -fsS -H 'Content-Type: application/json' -d '{"username":"admin","password":"test-only-backup-password"}' "$url/api/login" |
  node --input-type=module -e 'let s=""; for await (const x of process.stdin) s+=x; const t=JSON.parse(s).access_token; if(!t)process.exit(1); process.stdout.write(t)')
curl -fsS -X PUT -H 'Content-Type: application/json' -H "Authorization: Bearer $token" -d '{"platform_name":"Synthetic Restore Fixture"}' "$url/api/admin/settings" >/dev/null
stop_api
"$pg/bin/pg_ctl" -D "$root/pgdata" -m fast -w stop
flock "$root/stack.lock" bash -c 'if bash deploy/cloud-backup.sh >"$1" 2>"$2"; then exit 1; fi; grep -Fq "holds the lock" "$2"; test ! -s "$1"' _ "$work/lock.out" "$work/lock.err"
ln -s "$work" "$root/pgdata/reject-external"
refuse 'PGDATA contains a symlink'
rm -- "$root/pgdata/reject-external"
default_backup=$(bash deploy/cloud-backup.sh)
[[ "$default_backup" = "$root/backups/native-"* ]]
(cd "$default_backup"; sha256sum -c SHA256SUMS)
mkdir -m 700 "$work/backup volume"
mkdir -m 755 "$work/shared-backup"
ln -s "$work/backup volume" "$work/backup-link"
RENTAL_BACKUP_DIR=relative refuse 'must be an absolute path'
RENTAL_BACKUP_DIR="$work/not-mounted" refuse 'must already exist'
test ! -e "$work/not-mounted"
RENTAL_BACKUP_DIR="$root/pgdata" refuse 'must be outside the native runtime'
RENTAL_BACKUP_DIR="$work/backup-link/" refuse 'without symlinks'
RENTAL_BACKUP_DIR="$work/shared-backup" refuse 'have mode 0700'
external="$work/backup volume"
RENTAL_BACKUP_MOUNT="$external" refuse 'requires RENTAL_BACKUP_DIR'
RENTAL_BACKUP_DIR="$external" RENTAL_BACKUP_MOUNT="$external" refuse 'requires RENTAL_BACKUP_DIR'
# This existing private directory is writable but is not a mount point.
RENTAL_BACKUP_DIR="$external" RENTAL_BACKUP_MOUNT="$external" RENTAL_BACKUP_SOURCE='fixture:/backups' refuse 'Expected backup mount is absent'
test -z "$(find "$external" -mindepth 1 -print -quit)"
mkdir "$work/mount-check-bin"
cat >"$work/mount-check-bin/findmnt" <<'FINDMNT'
#!/usr/bin/env bash
set -eu
[[ $# = 5 && "$1" = -n && "$2" = -o && "$4" = -T && "$5" = "$RENTAL_BACKUP_DIR" ]]
case "$3" in
  TARGET) printf '%s\n' "$RENTAL_BACKUP_MOUNT" ;;
  SOURCE) printf '%s\n' 'fixture:/backups' ;;
  *) exit 1 ;;
esac
FINDMNT
chmod +x "$work/mount-check-bin/findmnt"
PATH="$work/mount-check-bin:$PATH" RENTAL_BACKUP_DIR="$external" RENTAL_BACKUP_MOUNT="$external" RENTAL_BACKUP_SOURCE='wrong:/backups' refuse 'Backup mount source does not match'
test -z "$(find "$external" -mindepth 1 -print -quit)"
backup=$(PATH="$work/mount-check-bin:$PATH" RENTAL_BACKUP_DIR="$external" RENTAL_BACKUP_MOUNT="$external" RENTAL_BACKUP_SOURCE='fixture:/backups' bash deploy/cloud-backup.sh)
[[ "$backup" = "$work/backup volume/native-"* ]]
test "$(find "$root/backups" -mindepth 1 -maxdepth 1 | wc -l)" -eq 1
test "$(find "$work/backup volume" -mindepth 1 -maxdepth 1 | wc -l)" -eq 1
test "$(stat -c '%a' "$backup")" = 700
test "$(stat -c '%a' "$backup/pgdata.tar.gz")" = 600
(cd "$backup"; sha256sum -c SHA256SUMS)
tar -tzf "$backup/pgdata.tar.gz" >"$work/files"
grep -qx 'pgdata/PG_VERSION' "$work/files"
if grep -Eq '(^|/)(credentials\.env|postmaster\.pid)$' "$work/files"; then exit 1; fi
cp -a -- "$backup" "$work/corrupt"
printf x >>"$work/corrupt/pgdata.tar.gz"
if (cd "$work/corrupt"; sha256sum -c SHA256SUMS >/dev/null 2>&1); then exit 1; fi
tar -C "$restore" -xzf "$backup/pgdata.tar.gz"
start_pg "$restore/pgdata"
start_api
curl -fsS "$url/api/settings" | grep -Fq 'Synthetic Restore Fixture'
echo 'PASS: cold-backup guards, checksum, corruption detection, and isolated PostgreSQL/API recovery.'
