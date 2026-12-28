#!/bin/sh
# Backs up the database to $BACKUP_DIR/orders-<timestamp>.dump
file="$BACKUP_DIR/orders-$(date -u +%Y%m%dT%H%M%SZ).dump"

pg_dump --format=custom > "$file" 2>> /tmp/backup-errors.log

echo "$(date -u +%FT%TZ) backup completed: $file"
