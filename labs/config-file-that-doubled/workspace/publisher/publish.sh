#!/bin/sh
# The signals team's publisher. It is not ours: leave it as it is.
# It asks the database for the signals and replaces the file. The database cluster
# is part way through a permissions change, and not every node has it yet.

signals() {
    awk -v copies="$1" 'BEGIN {
        split("trips rides wallet device phone gps battery dock card refund", subject, " ")
        split("age speed count distance failures changes score gap rate spread streak size", measure, " ")
        for (copy = 1; copy <= copies; copy++)
            for (i = 1; i <= 10; i++)
                for (j = 1; j <= 12; j++)
                    printf "%s{\"name\": \"%s_%s\", \"weight\": %d}", (copy + i + j > 3 ? ", " : ""), subject[i], measure[j], 1 + (i + j) % 5
    }'
}

publish() {
    version=$(date -u +%FT%TZ)
    printf '{"version": "%s", "signals": [%s]}\n' "$version" "$(signals "$1")" > /rules/signals.json.new
    mv /rules/signals.json.new /rules/signals.json
    echo "published signals.json $version: $(grep -o '"name"' /rules/signals.json | wc -l) signals"
}

while true; do
    publish 1 # A node without the change answered.
    sleep 10
    publish 2 # A node with the change answered.
    sleep 10
done
