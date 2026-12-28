#!/bin/sh
# Scheduler: runs the cleanup job, waits, repeats. A failed run is started again.
while true; do
    sh /app/cleanup.sh || echo "$(date -u +%FT%TZ) cleanup failed, starting again" >&2
    sleep "$RUN_INTERVAL_SECONDS"
done
