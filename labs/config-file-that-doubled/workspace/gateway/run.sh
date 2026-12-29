#!/bin/sh
# Supervisor: starts the gateway again whenever it exits.
while true; do
    /usr/local/bin/gateway
    echo "gateway exited with status $?, restarting" >&2
    sleep 1
done
