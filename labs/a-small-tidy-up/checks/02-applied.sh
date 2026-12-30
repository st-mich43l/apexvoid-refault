. /opt/rehearse.sh
apply_change || { echo "apply.sh could not apply your files:"; grep -v '^$' /tmp/r/apply.log | tail -n 8; exit 1; }
intact || { echo "After your change the library's records are not all there, in the same database."; exit 1; }
for address in module.records.postgresql_role.owner module.records.postgresql_database.loans; do
  tf infra state list | grep -qxF "$address" || { echo "The new names are not there: $address is missing."; exit 1; }
done
tf infra plan -no-color -input=false -detailed-exitcode > /tmp/r/again.log 2>&1 ||
  { echo "A second plan still has changes to make:"; grep -v '^$' /tmp/r/again.log | tail -n 8; exit 1; }
