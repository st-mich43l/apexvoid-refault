work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/out"

if ! BACKUP_DIR="$work/out" timeout 60 sh /app/backup.sh < /dev/null > "$work/log" 2>&1; then
    echo "backup.sh exited with an error. Its last output was:"
    tail -n 5 "$work/log"
    exit 1
fi

dump=$(ls -t "$work"/out/*.dump 2> /dev/null | head -n 1)
[ -n "$dump" ] || { echo "backup.sh reported success but wrote no .dump file to \$BACKUP_DIR."; exit 1; }
[ -s "$dump" ] || { echo "backup.sh reported success, but the .dump file is 0 bytes."; exit 1; }

pg_restore --list "$dump" > "$work/toc" 2>&1 || { echo "pg_restore cannot read the .dump file."; exit 1; }
for table in customers orders; do
    grep -q "TABLE DATA public $table " "$work/toc" || { echo "The dump has no data for the $table table."; exit 1; }
done
