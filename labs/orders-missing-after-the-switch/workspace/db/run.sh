#!/bin/sh
# Runs one database server, and rebuilds it when asked through /cluster.
set -eu
name=$1
export PGDATA=/var/lib/postgresql/data/shop
[ "$(id -u)" = 0 ] && {
    mkdir -p /cluster && chmod 0777 /cluster
    exec gosu postgres sh "$0" "$@"
}

stop() {
    [ -f "$PGDATA/postmaster.pid" ] && pg_ctl stop -m immediate -w > /dev/null 2>&1 || true
}

start() {
    postgres -D "$PGDATA" &
    until pg_isready -q -U postgres; do sleep 0.2; done
}

primary() { # $1: the settings file to add
    stop
    rm -rf "$PGDATA"
    initdb -U postgres --auth=trust -D "$PGDATA" > /dev/null
    cp "$1" "$PGDATA/site.conf"
    cat >> "$PGDATA/postgresql.conf" <<CONF
listen_addresses = '*'
shared_buffers = 16MB
log_line_prefix = '%t '
include = 'site.conf'
CONF
    printf 'host all all all trust\nhost replication all all trust\n' >> "$PGDATA/pg_hba.conf"
    start
    # The copy does not exist yet, so do not wait for it, whatever the settings say.
    export PGOPTIONS='-c synchronous_commit=local'
    createdb -U postgres shop
    psql -q -U postgres -d shop -v ON_ERROR_STOP=1 -f /shop/schema.sql
    unset PGOPTIONS
}

standby() {
    stop
    rm -rf "$PGDATA"
    until pg_basebackup -h wan -p 5432 -U postgres -D "$PGDATA" -X stream -c fast; do
        rm -rf "$PGDATA"
        sleep 1
    done
    cp /shop/west.conf "$PGDATA/site.conf"
    echo "primary_conninfo = 'host=wan port=5432 user=postgres application_name=db_west'" >> "$PGDATA/postgresql.auto.conf"
    touch "$PGDATA/standby.signal"
    start
}

trap 'stop; exit 0' TERM INT
rm -f "/cluster/$name.command" "/cluster/$name.done"
while :; do
    if [ -f "/cluster/$name.command" ]; then
        command=$(cat "/cluster/$name.command")
        rm "/cluster/$name.command"
        case $command in
            primary) primary /shop/east.conf ;;
            primary-as-it-was) primary /dev/null ;;
            standby) standby ;;
        esac
        echo "$command" > "/cluster/$name.done"
    fi
    sleep 0.3 &
    wait $!
done
