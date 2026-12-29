# How many different blocks the journal lists.
journal="$DATA_DIR/journal/freed-blocks.log"
[ -s "$journal" ] || { echo "$journal is missing or empty" >&2; exit 1; }
awk 'NF == 3 { print $2 }' "$journal" | sort -u | wc -l
