#!/usr/bin/env bash
# Copy a stopped native PostgreSQL cluster; never stop or initialize it here.
set -euo pipefail
umask 077
: "${RENTAL_NATIVE_ROOT:?Set the existing native runtime directory}"
fail(){ printf '%s\n' "$*" >&2; exit 1; }
root=$(realpath -e -- "$RENTAL_NATIVE_ROOT")
data="$root/pgdata"
pg="$root/postgres"
[[ -d "$data" && ! -L "$data" && -s "$data/PG_VERSION" && -f "$data/global/pg_control" ]] ||
  fail 'No native PostgreSQL cluster found; nothing was backed up.'
[[ -x "$pg/bin/pg_ctl" ]] || fail 'Native pg_ctl is missing.'
[[ ! -L "$root/stack.lock" ]] || fail 'Refusing a symlinked runtime lock.'
exec 8>>"$root/stack.lock"
flock -n 8 || fail 'Native stack is running or another operation holds the lock.'
export LD_LIBRARY_PATH="$pg/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
if "$pg/bin/pg_ctl" -D "$data" status >/dev/null; then
  fail 'PostgreSQL is running; stop it gracefully before a cold backup.'
else
  rc=$?
  [[ $rc = 3 ]] || fail 'Could not confirm PostgreSQL is stopped.'
fi
links=$(find "$data" -type l -print -quit)
[[ -z "$links" ]] || fail 'PGDATA contains a symlink; back up external tablespaces or WAL separately.'
[[ ! -L "$root/backups" ]] || fail 'Refusing a symlinked backup directory.'
mkdir -p -- "$root/backups"
stage=$(mktemp -d "$root/backups/.partial-XXXXXXXX")
cleanup(){ rm -rf -- "$stage"; }
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
tar --exclude=pgdata/postmaster.pid -C "$root" -czf "$stage/pgdata.tar.gz" pgdata
tar -C "$root" -dzf "$stage/pgdata.tar.gz"
(cd "$stage"; sha256sum pgdata.tar.gz > SHA256SUMS; sha256sum -c SHA256SUMS >&2)
out="$root/backups/native-$(date -u +%Y%m%dT%H%M%SZ)-${stage##*-}"
mv -T --no-clobber -- "$stage" "$out"
[[ ! -e "$stage" ]] || fail 'Backup destination already exists.'
trap - EXIT
printf '%s\n' "$out"
