#!/bin/sh
# Disk monitor: exit 0 while all is well, anything else raises an alert.
set -eu

used=$(df -P "$DATA_DIR" | awk 'NR == 2 { sub(/%/, "", $5); print $5 }')
free=$((100 - used))

if [ "$free" -lt "$MIN_FREE_PERCENT" ]; then
    echo "DISK ALERT: $free% free on $DATA_DIR, the minimum is $MIN_FREE_PERCENT%" >&2
    exit 1
fi
echo "OK: $free% free on $DATA_DIR"
