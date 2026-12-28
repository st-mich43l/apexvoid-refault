#!/bin/sh
# Backs up the database to $BACKUP_DIR/orders-<timestamp>.dump
set -eu

file="$BACKUP_DIR/orders-$(date -u +%Y%m%dT%H%M%SZ).dump"
partial="$file.partial"
trap 'rm -f "$partial"' EXIT

pg_dump --format=custom --file="$partial"
pg_restore --list "$partial" > /dev/null
mv "$partial" "$file"

echo "$(date -u +%FT%TZ) backup completed: $file ($(wc -c < "$file") bytes)"
