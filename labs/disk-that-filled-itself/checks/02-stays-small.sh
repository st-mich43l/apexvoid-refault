# The cleanup job, run over and over on a private folder, against a store that
# refuses one block. The folder stays in /tmp, which lives in memory.
work=$(mktemp -d)
mkdir "$work/data"
awk 'BEGIN { for (i = 1; i <= 200; i++) printf "blk-%05d\n", i }' > "$work/blocks"
cat > "$work/store.sh" <<'STORE'
free_block() {
    if [ "$1" = blk-00150 ]; then
        echo "store: InternalError while freeing $1" >&2
        return 1
    fi
}
STORE

job() {
    DATA_DIR="$work/data" BLOCK_LIST="$work/blocks" STORE_LIB="$work/store.sh" \
        timeout 20 sh /app/cleanup.sh < /dev/null > "$work/log" 2>&1
    if [ $? -ge 124 ]; then
        echo "One run of cleanup.sh did not finish within 20 s. A run has to end, whatever the store answers."
        exit 1
    fi
}
size() { find "$work/data" -type f -exec cat {} + | wc -c; }

job
first=$(size)
for run in 2 3 4 5 6 7 8 9 10; do job; done
last=$(size)

if [ "$last" -gt $((first * 2 + 4096)) ]; then
    echo "After one run of the job, its data folder holds $first bytes."
    echo "After ten runs over the same list it holds $last bytes."
    echo "A disk of any size fills up in the end."
    exit 1
fi
