work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/out"
failed=0

if PGHOST=unreachable.invalid BACKUP_DIR="$work/out" timeout 60 sh /app/backup.sh < /dev/null > /dev/null 2>&1; then
    echo "The database was unreachable, but backup.sh still exited with success."
    failed=1
fi
if ls "$work"/out/*.dump > /dev/null 2>&1; then
    echo "The failed run left a .dump file that looks like a real backup."
    failed=1
fi
exit "$failed"
