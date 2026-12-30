# How an approved change reaches a server: sh apply.sh
set -eu
cd "$(dirname "$0")"
plan=$(mktemp)
tofu plan -input=false -out="$plan"

# Read the plan the way a machine can, and refuse one that would destroy stored
# data, whatever the reason.
lost=$(tofu show -json "$plan" | jq -r '.resource_changes[]?
  | select(.type == "postgresql_database" and (.change.actions | index("delete")))
  | .address')
if [ -n "$lost" ]; then
  echo "Refused. This plan destroys stored data:" >&2
  echo "$lost" >&2
  exit 1
fi
tofu apply -input=false "$plan"
