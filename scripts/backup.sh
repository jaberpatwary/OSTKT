#!/bin/sh
set -eu

: "${PGHOST:?PGHOST is required}"
: "${PGDATABASE:?PGDATABASE is required}"
: "${PGUSER:?PGUSER is required}"
: "${PGPASSWORD:?PGPASSWORD is required}"

BACKUP_DIR=${BACKUP_DIR:-/backups}
ATTACHMENT_DIR=${ATTACHMENT_DIR:-/attachments}
BACKUP_INTERVAL_SECONDS=${BACKUP_INTERVAL_SECONDS:-86400}
BACKUP_RETENTION_DAYS=${BACKUP_RETENTION_DAYS:-30}
OFFSITE_BACKUP_REQUIRED=${OFFSITE_BACKUP_REQUIRED:-false}
RESTIC_REPOSITORY=${RESTIC_REPOSITORY:-}
RESTIC_PASSWORD=${RESTIC_PASSWORD:-}
RESTIC_KEEP_DAILY=${RESTIC_KEEP_DAILY:-30}
RESTIC_CACHE_DIR=${RESTIC_CACHE_DIR:-/tmp/restic-cache}

case "$BACKUP_INTERVAL_SECONDS:$BACKUP_RETENTION_DAYS" in
	*[!0-9:]*|:*) echo "backup interval and retention must be positive integers" >&2; exit 2 ;;
esac
if [ "$BACKUP_INTERVAL_SECONDS" -lt 60 ] || [ "$BACKUP_RETENTION_DAYS" -lt 1 ]; then
	echo "backup interval must be at least 60 seconds and retention at least 1 day" >&2
	exit 2
fi
case "$OFFSITE_BACKUP_REQUIRED" in true|false) ;; *) echo "OFFSITE_BACKUP_REQUIRED must be true or false" >&2; exit 2 ;; esac
if [ "$OFFSITE_BACKUP_REQUIRED" = true ] && [ -z "$RESTIC_REPOSITORY" ]; then
	echo "RESTIC_REPOSITORY is required when offsite backup is mandatory" >&2
	exit 2
fi
if [ -n "$RESTIC_REPOSITORY" ] && [ -z "$RESTIC_PASSWORD" ]; then
	echo "RESTIC_PASSWORD is required when RESTIC_REPOSITORY is configured" >&2
	exit 2
fi
case "$RESTIC_KEEP_DAILY" in *[!0-9]*|"") echo "RESTIC_KEEP_DAILY must be a positive integer" >&2; exit 2 ;; esac
if [ "$RESTIC_KEEP_DAILY" -lt 1 ]; then echo "RESTIC_KEEP_DAILY must be at least 1" >&2; exit 2; fi

mkdir -p "$BACKUP_DIR" "$ATTACHMENT_DIR"
echo "Backup worker ready; interval=${BACKUP_INTERVAL_SECONDS}s retention=${BACKUP_RETENTION_DAYS}d"

while :; do
	stamp=$(date -u +%Y%m%dT%H%M%SZ)
	db_tmp="$BACKUP_DIR/$stamp.dump.tmp"
	files_tmp="$BACKUP_DIR/$stamp-attachments.tar.gz.tmp"
	db_final="$BACKUP_DIR/$stamp.dump"
	files_final="$BACKUP_DIR/$stamp-attachments.tar.gz"
	ready="$BACKUP_DIR/$stamp.complete"
	offsite_ready="$BACKUP_DIR/$stamp.offsite.complete"

	if pg_dump --format=custom --no-owner --no-acl --file="$db_tmp" \
		&& pg_restore --list "$db_tmp" >/dev/null \
		&& tar -czf "$files_tmp" -C "$ATTACHMENT_DIR" . \
		&& tar -tzf "$files_tmp" >/dev/null; then
		mv "$db_tmp" "$db_final"
		mv "$files_tmp" "$files_final"
		: > "$ready"
		echo "Backup completed: $stamp"
		if [ -n "$RESTIC_REPOSITORY" ]; then
			export RESTIC_REPOSITORY RESTIC_PASSWORD RESTIC_CACHE_DIR
			remote_ready=true
			if ! restic cat config >/dev/null 2>&1; then
				if ! restic init; then remote_ready=false; fi
			fi
			if [ "$remote_ready" = true ] && restic backup --tag "$stamp" "$db_final" "$files_final" \
				&& restic forget --keep-daily "$RESTIC_KEEP_DAILY" --prune; then
				: > "$offsite_ready"
				echo "Encrypted offsite backup completed: $stamp"
			else
				rm -f "$offsite_ready"
				echo "Offsite backup failed: $stamp" >&2
			fi
		elif [ "$OFFSITE_BACKUP_REQUIRED" = true ]; then
			echo "Offsite backup is required but no repository is configured" >&2
		fi
	else
		rm -f "$db_tmp" "$files_tmp" "$db_final" "$files_final" "$ready" "$offsite_ready"
		echo "Backup failed: $stamp" >&2
	fi

	find "$BACKUP_DIR" -type f -mtime "+$BACKUP_RETENTION_DAYS" -exec rm -f {} +
	sleep "$BACKUP_INTERVAL_SECONDS"
done
