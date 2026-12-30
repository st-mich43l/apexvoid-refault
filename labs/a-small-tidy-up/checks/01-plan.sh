. /opt/rehearse.sh
tf infra plan -no-color -input=false -out=/tmp/r/plan > /tmp/r/plan.log 2>&1 ||
  { echo "OpenTofu cannot plan your files:"; grep -v '^$' /tmp/r/plan.log | tail -n 10; exit 1; }
tf infra show -json /tmp/r/plan > /tmp/r/plan.json
jq -e '[.resource_changes[]? | select(.change.actions | index("delete"))] | length == 0' /tmp/r/plan.json > /dev/null ||
  { echo "Applied to a fresh copy of the system as it was, your files would not keep what is there."; exit 1; }
for address in module.records.postgresql_role.owner module.records.postgresql_database.loans; do
  jq -e --arg a "$address" '[.planned_values.root_module.child_modules[]?.resources[]?.address] | index($a) != null' /tmp/r/plan.json > /dev/null ||
    { echo "The new names are not there: $address is missing."; exit 1; }
done
