# Runs the cleanup job against a store that refuses one block every time and
# another block twice, then reads the journal the way billing does.
work=$(mktemp -d)
mkdir "$work/data"
: > "$work/freed"
awk 'BEGIN { for (i = 1; i <= 200; i++) printf "blk-%05d\n", i }' > "$work/first"
awk 'BEGIN { for (i = 201; i <= 300; i++) printf "blk-%05d\n", i }' > "$work/second"
cat > "$work/store.sh" <<STORE
free_block() {
    case "\$1" in
        blk-00120)
            echo "store: InternalError while freeing \$1" >&2
            return 1 ;;
        blk-00060)
            echo x >> "$work/tries"
            if [ "\$(wc -l < "$work/tries")" -le 2 ]; then
                echo "store: SlowDown while freeing \$1" >&2
                return 1
            fi ;;
    esac
    echo "\$1" >> "$work/freed"
}
STORE

journal="$work/data/journal/freed-blocks.log"
job() {
    DATA_DIR="$work/data" BLOCK_LIST="$1" STORE_LIB="$work/store.sh" \
        timeout 20 sh /app/cleanup.sh < /dev/null > "$work/log" 2>&1
    if [ $? -ge 124 ]; then
        echo "One run of cleanup.sh did not finish within 20 s. A run has to end, whatever the store answers."
        exit 1
    fi
}
# The blocks the journal records as freed: lines of "<time> <block> freed".
recorded() { awk 'NF == 3 && $3 == "freed" { print $2 }' "$journal" 2> /dev/null | sort -u; }
# Prints the lines of the first file that are not in the second.
not_in() { awk -v seen="$2" 'BEGIN { while ((getline line < seen) > 0) known[line] = 1 } !($0 in known)' "$1"; }

failed=0
report() {
    count=$(wc -l < "$1")
    if [ "$count" -gt 0 ]; then
        echo "$2: $count in all, the first is $(head -n 1 "$1")."
        failed=1
    fi
}

for run in 1 2 3 4 5; do job "$work/first"; done
recorded > "$work/early"
sort -u "$work/freed" > "$work/accepted"
grep -v -x blk-00120 "$work/first" > "$work/wanted"

not_in "$work/wanted" "$work/early" > "$work/missing"
report "$work/missing" "Blocks the store is willing to free that the journal does not show as freed"
not_in "$work/early" "$work/accepted" > "$work/false"
report "$work/false" "Blocks the journal shows as freed that the store never freed"

# A week later the list has new blocks, and the old ones are no longer on it.
for run in 1 2 3; do job "$work/second"; done
recorded > "$work/late"
not_in "$work/early" "$work/late" > "$work/forgotten"
report "$work/forgotten" "Blocks recorded earlier that have since left the journal, so billing still charges for them"
not_in "$work/second" "$work/late" > "$work/unrecorded"
report "$work/unrecorded" "Blocks from the newer list that the journal does not show as freed"

exit "$failed"
