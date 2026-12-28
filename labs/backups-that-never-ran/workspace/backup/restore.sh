#!/bin/sh
# Usage: restore.sh <file> <database>
# Replaces <database> with the contents of the backup.
set -eu

file=$1
database=$2

dropdb --if-exists "$database"
createdb "$database"
pg_restore --exit-on-error --no-owner --dbname="$database" "$file"
echo "restored $file into $database"
