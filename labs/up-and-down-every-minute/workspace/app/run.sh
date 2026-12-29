#!/bin/sh
# Supervisor: starts the app again whenever it exits.
while true; do
    /usr/local/bin/app
    echo "app exited with status $?, restarting" >&2
    sleep 3
done
