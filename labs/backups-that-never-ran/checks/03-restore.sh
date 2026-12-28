work=$(mktemp -d)
mkdir "$work/out"
marker="refault-check-$$@example.test"
target="refault_check_$$"
cleanup() {
    psql -qc "DELETE FROM customers WHERE email = '$marker'" > /dev/null 2>&1
    dropdb --if-exists "$target" > /dev/null 2>&1
    rm -rf "$work"
}
trap cleanup EXIT

# A row added now must come back, so an old or canned backup cannot pass.
psql -qc "INSERT INTO customers (email) VALUES ('$marker')" || { echo "Cannot write to the source database."; exit 1; }
BACKUP_DIR="$work/out" timeout 60 sh /app/backup.sh < /dev/null > /dev/null 2>&1
dump=$(ls -t "$work"/out/*.dump 2> /dev/null | head -n 1)
[ -s "$dump" ] || { echo "There is no usable backup to restore yet."; exit 1; }

if ! timeout 120 sh /app/restore.sh "$dump" "$target" < /dev/null > "$work/log" 2>&1; then
    echo "restore.sh failed. Its last output was:"
    tail -n 5 "$work/log"
    exit 1
fi

found=$(psql -Atd "$target" -c "SELECT count(*) FROM customers WHERE email = '$marker'" 2> /dev/null)
[ "$found" = 1 ] || { echo "The restored database is missing a customer added just before the backup."; exit 1; }
want=$(psql -Atc "SELECT count(*) FROM orders")
got=$(psql -Atd "$target" -c "SELECT count(*) FROM orders" 2> /dev/null)
[ "$want" = "$got" ] || { echo "The source has $want orders, but the restored database has ${got:-none}."; exit 1; }
