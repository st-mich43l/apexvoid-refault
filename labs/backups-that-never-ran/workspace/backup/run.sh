#!/bin/sh
# Scheduler: runs the backup, waits, repeats.
while true; do
    sh /app/backup.sh || echo "$(date -u +%FT%TZ) backup job exited with an error" >&2
    sleep "$BACKUP_INTERVAL_SECONDS"
done
