#!/bin/sh
# Health check: is there a recent, usable backup in $BACKUP_DIR?
set -eu

fail() {
    echo "BACKUP ALERT: $1" >&2
    exit 1
}

newest=$(ls -t "$BACKUP_DIR"/*.dump 2> /dev/null | head -n 1)

[ -n "$newest" ] || fail "no backup found in $BACKUP_DIR"
[ -s "$newest" ] || fail "$newest is empty"
[ -n "$(find "$newest" -mmin "-$MAX_AGE_MINUTES")" ] || fail "$newest is older than $MAX_AGE_MINUTES minutes"
pg_restore --list "$newest" > /dev/null 2>&1 || fail "$newest cannot be read"

echo "OK: $newest"
