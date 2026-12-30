. /opt/rehearse.sh
apply_change && intact || { echo "Your change does not yet apply with the records kept."; exit 1; }
cat > /tmp/r/infra/zz_reports.tf <<'TF'
resource "postgresql_role" "reports" {
  name = "library_reports"
}
TF
apply_change || { echo "apply.sh refused a change that only adds a role:"; grep -v '^$' /tmp/r/apply.log | tail -n 8; exit 1; }
[ "$(psql -qAt -c "select count(*) from pg_roles where rolname = 'library_reports'")" = 1 ] ||
  { echo "apply.sh said it succeeded, and the new role is not there."; exit 1; }
