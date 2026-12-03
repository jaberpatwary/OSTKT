#!/bin/sh
set -eu

: "${PGHOST:?PGHOST is required}"
: "${PGDATABASE:?PGDATABASE is required}"
: "${PGUSER:?PGUSER is required}"
: "${PGPASSWORD:?PGPASSWORD is required}"

BACKUP_DIR=${BACKUP_DIR:-/backups}
stamp=${1:-}
if [ -z "$stamp" ]; then
	for marker in "$BACKUP_DIR"/*.complete; do
		[ -f "$marker" ] || continue
		case "$marker" in *.offsite.complete) continue ;; esac
		stamp=${marker##*/}
		stamp=${stamp%.complete}
	done
fi
case "$stamp" in
	[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]T[0-9][0-9][0-9][0-9][0-9][0-9]Z) ;;
	*) echo "Usage: verify-backup.sh [YYYYMMDDThhmmssZ]" >&2; exit 2 ;;
esac

db_file="$BACKUP_DIR/$stamp.dump"
files_file="$BACKUP_DIR/$stamp-attachments.tar.gz"
restore_tmp=""
if [ ! -f "$db_file" ] || [ ! -f "$files_file" ]; then
	if [ -z "${RESTIC_REPOSITORY:-}" ] || [ -z "${RESTIC_PASSWORD:-}" ]; then
		echo "Local backup set is incomplete and no encrypted offsite repository is configured" >&2
		exit 1
	fi
	RESTIC_CACHE_DIR=${RESTIC_CACHE_DIR:-/tmp/restic-cache}
	export RESTIC_REPOSITORY RESTIC_PASSWORD RESTIC_CACHE_DIR
	restore_tmp=$(mktemp -d)
	trap 'rm -rf "$restore_tmp"' EXIT INT TERM
	restic restore latest --tag "$stamp" --target "$restore_tmp"
	db_file="$restore_tmp$BACKUP_DIR/$stamp.dump"
	files_file="$restore_tmp$BACKUP_DIR/$stamp-attachments.tar.gz"
fi

if [ ! -f "$db_file" ] || [ ! -f "$files_file" ]; then
	echo "The backup set $stamp is incomplete" >&2
	exit 1
fi
pg_restore --list "$db_file" >/dev/null
tar -tzf "$files_file" >/dev/null
pg_restore --no-owner --no-acl --exit-on-error --dbname="$PGDATABASE" "$db_file"
table_count=$(psql --set=ON_ERROR_STOP=1 --tuples-only --no-align \
	-c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public'" "$PGDATABASE")
case "$table_count" in ''|*[!0-9]*) echo "Could not verify restored database tables" >&2; exit 1 ;; esac
if [ "$table_count" -lt 1 ]; then echo "Restored database contains no public tables" >&2; exit 1; fi
echo "Backup $stamp verified: PostgreSQL restore succeeded ($table_count tables); attachment archive is readable."
