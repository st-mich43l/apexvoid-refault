#!/bin/sh
# Frees the storage blocks that no document uses any more, and records each one in
# the journal. Billing reads the journal to stop charging for them.
set -eu

journal="$DATA_DIR/journal/freed-blocks.log"
mkdir -p "$DATA_DIR/journal"
touch "$journal"
. "$STORE_LIB"

# One line for each block is all billing needs. The result is held in memory and
# then written over the journal, which works even when the data disk is full.
kept=$(awk 'NF == 3 && !seen[$2]++' "$journal")
printf '%s\n' "$kept" > "$journal"

# Only the blocks the journal does not have yet.
todo=$(awk -v journal="$journal" '
    BEGIN { while ((getline line < journal) > 0) { split(line, field, " "); recorded[field[2]] = 1 } }
    !($1 in recorded)
' "$BLOCK_LIST")

now=$(date -u +%FT%TZ)
refused=0
for block in $todo; do
    if free_block "$block"; then
        echo "$now $block freed" >> "$journal"
    else
        refused=$((refused + 1))
    fi
done

if [ "$refused" -gt 0 ]; then
    echo "cleanup: the store refused $refused blocks, trying them again next run" >&2
    exit 1
fi
echo "cleanup: finished"
