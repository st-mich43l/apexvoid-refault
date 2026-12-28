work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/good" "$work/missing" "$work/old" "$work/empty" "$work/corrupt"
failed=0

monitor() {
    BACKUP_DIR="$work/$1" MAX_AGE_MINUTES=10 timeout 20 sh /app/check_backup.sh < /dev/null > /dev/null 2>&1
}
must_alert() {
    if monitor "$1"; then
        echo "check_backup.sh reports OK when the newest backup is $2."
        failed=1
    fi
}

must_alert missing "missing"

BACKUP_DIR="$work/good" timeout 60 sh /app/backup.sh < /dev/null > /dev/null 2>&1
good=$(ls -t "$work"/good/*.dump 2> /dev/null | head -n 1)
[ -s "$good" ] || { echo "Fix backup.sh first. The other cases need one good backup."; exit 1; }
name=$(basename "$good")

if ! monitor good; then
    echo "check_backup.sh raises an alert for a fresh, valid backup."
    failed=1
fi

cp "$good" "$work/old/orders-20200101T000000Z.dump"
touch -d "2020-01-01 00:00:00" "$work/old/orders-20200101T000000Z.dump"
must_alert old "years old"

: > "$work/empty/$name"
must_alert empty "0 bytes"

head -c 200 "$good" > "$work/corrupt/$name"
must_alert corrupt "corrupt"

exit "$failed"
