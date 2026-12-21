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
if [[ -v RENTAL_BACKUP_DIR ]]; then
  [[ "$RENTAL_BACKUP_DIR" = /* ]] || fail 'Backup directory must be an absolute path.'
  [[ -d "$RENTAL_BACKUP_DIR" ]] || fail 'External backup directory must already exist; check the backup mount.'
  backup_dir=$(realpath -e -- "$RENTAL_BACKUP_DIR")
  [[ "${RENTAL_BACKUP_DIR%/}" = "$backup_dir" ]] || fail 'Use the canonical backup directory, without symlinks.'
  case "$backup_dir/" in "$root/"*) fail 'External backup directory must be outside the native runtime.';; esac
  [[ -O "$backup_dir" && "$(stat -c %a -- "$backup_dir")" = 700 ]] ||
    fail 'External backup directory must be owned by the backup user and have mode 0700.'
else
  backup_dir="$root/backups"
  [[ ! -L "$backup_dir" ]] || fail 'Refusing a symlinked backup directory.'
  mkdir -p -- "$backup_dir"
fi
verify_backup_mount(){
  local actual_mount actual_source
  [[ "$backup_dir" -ef . ]] || fail 'The backup directory changed while preparing the backup.'
  actual_mount=$(findmnt -n -o TARGET -T "$backup_dir") ||
    fail 'Could not identify the filesystem containing the backup directory.'
  [[ "$actual_mount" = "$mount" ]] || fail 'Expected backup mount is absent or the directory is on a different mount.'
  actual_source=$(findmnt -n -o SOURCE -T "$backup_dir") ||
    fail 'Could not identify the backup mount source.'
  [[ "$actual_source" = "$RENTAL_BACKUP_SOURCE" ]] || fail 'Backup mount source does not match the expected source.'
}
strict=0
if [[ -v RENTAL_BACKUP_MOUNT || -v RENTAL_BACKUP_SOURCE ]]; then
  [[ -n "${RENTAL_BACKUP_DIR:-}" && -n "${RENTAL_BACKUP_MOUNT:-}" && -n "${RENTAL_BACKUP_SOURCE:-}" ]] ||
    fail 'Strict mount checking requires RENTAL_BACKUP_DIR, RENTAL_BACKUP_MOUNT and RENTAL_BACKUP_SOURCE together.'
  [[ "$RENTAL_BACKUP_MOUNT" = /* && -d "$RENTAL_BACKUP_MOUNT" ]] ||
    fail 'Expected backup mount must be an existing absolute directory.'
  mount=$(realpath -e -- "$RENTAL_BACKUP_MOUNT")
  [[ "$mount" != / && "$mount" = "${RENTAL_BACKUP_MOUNT%/}" ]] ||
    fail 'Use a canonical backup mount path other than /, without symlinks.'
  case "$backup_dir/" in "$mount/"*) ;; *) fail 'Backup directory must be on the expected mount.';; esac
  command -v findmnt >/dev/null || fail 'findmnt is required for strict mount checking.'
  strict=1
fi
# Keep relative writes on the checked directory even if the mount path is moved.
cd -- "$backup_dir"
if ((strict)); then verify_backup_mount; fi
stage=$(mktemp -d .partial-XXXXXXXX)
cleanup(){ rm -rf -- "$stage"; }
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
tar --exclude=pgdata/postmaster.pid -C "$root" -czf "$stage/pgdata.tar.gz" pgdata
tar -C "$root" -dzf "$stage/pgdata.tar.gz"
(cd "$stage"; sha256sum pgdata.tar.gz > SHA256SUMS; sha256sum -c SHA256SUMS >&2)
if ((strict)); then verify_backup_mount; fi
out="native-$(date -u +%Y%m%dT%H%M%SZ)-${stage##*-}"
mv -T --no-clobber -- "$stage" "$out"
[[ ! -e "$stage" ]] || fail 'Backup destination already exists.'
trap - EXIT
printf '%s\n' "$backup_dir/$out"
