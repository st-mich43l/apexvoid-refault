# Bytes in the newest file in $BACKUP_DIR. Just after a start there may be none yet.
tries=0
while [ -z "$(ls -A "$BACKUP_DIR")" ]; do
    tries=$((tries + 1))
    [ "$tries" -le 30 ] || { echo "no file appeared in $BACKUP_DIR" >&2; exit 1; }
    sleep 1
done
stat -c %s "$BACKUP_DIR/$(ls -t "$BACKUP_DIR" | head -n 1)"
