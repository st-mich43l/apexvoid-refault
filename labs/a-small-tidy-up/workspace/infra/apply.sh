# How an approved change reaches a server: sh apply.sh
set -eu
cd "$(dirname "$0")"
tofu apply -input=false -auto-approve
