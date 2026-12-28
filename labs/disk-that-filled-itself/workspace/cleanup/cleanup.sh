#!/bin/sh
# Frees the storage blocks that no document uses any more, and records each one in
# the journal. Billing reads the journal to stop charging for them.
set -eu

journal="$DATA_DIR/journal/freed-blocks.log"
mkdir -p "$DATA_DIR/journal"
. "$STORE_LIB"

# Whatever was freed is written down, even if the run stops half way.
freed=""
trap 'printf "%s" "$freed" >> "$journal"' EXIT

echo "cleanup: $(wc -l < "$BLOCK_LIST") blocks to free"
now=$(date -u +%FT%TZ)
while read -r block; do
    free_block "$block"
    freed="$freed$now $block freed
"
done < "$BLOCK_LIST"
echo "cleanup: finished"
