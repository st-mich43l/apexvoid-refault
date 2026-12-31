#!/bin/sh
# Records what a broken lab shows, for the case on the website:
#   scripts/record-case.sh <lab>          runs the lab and writes labs/<lab>/case/recording.json
#   scripts/record-case.sh --check <lab>  runs it again and fails if the recording no longer holds
# The commands of a lab are listed in labs/<lab>/case/case.json.
cd "$(dirname "$0")/.." && exec go run ./cmd/record-case "$@"
