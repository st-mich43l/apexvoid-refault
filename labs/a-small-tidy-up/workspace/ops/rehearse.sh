# Builds a second copy of what runs today on this container's own server, loads
# the records, and copies your files beside it. Nothing here can reach the live
# server. The checks start from this.
export PGHOST=localhost PGUSER=postgres PGPASSWORD=lab TF_VAR_db_host=localhost
for _ in $(seq 60); do pg_isready -q && break; sleep 1; done

psql -qAt -c "select format('drop database %I with (force);', datname) from pg_database where not datistemplate and datname <> 'postgres'" | psql -q
psql -qAt -c "select format('drop role %I;', rolname) from pg_roles where rolname !~ '^pg_' and rolname <> 'postgres'" | psql -q
rm -rf /tmp/r && mkdir -p /tmp/r/today /tmp/r/infra
cp /opt/today/main.tf /tmp/r/today/
cp -R /work/infra/. /tmp/r/infra/

# tf FOLDER ARGS runs OpenTofu in one of the two copies, on the rehearsal state.
tf() { folder=$1; shift; TF_DATA_DIR=/tmp/r/data-$folder tofu -chdir=/tmp/r/$folder "$@"; }
start_in() {
  tf "$1" init -no-color -input=false -backend-config=path=/tmp/r/state > /tmp/r/init.log 2>&1 ||
    { echo "OpenTofu cannot start in your infra folder:"; grep -v '^$' /tmp/r/init.log | tail -n 8; exit 1; }
}
# plain FILE takes the colour codes out, so that a failure reads cleanly.
plain() { sed -i "s/$(printf '\033')\[[0-9;]*m//g" "$1"; }
apply_change() {
  TF_DATA_DIR=/tmp/r/data-infra sh /tmp/r/infra/apply.sh > /tmp/r/apply.log 2>&1
  code=$?
  plain /tmp/r/apply.log
  return $code
}
database() { psql -qAt -c "select oid from pg_database where datname = 'library'"; }
loans() { psql -qAt -d library -c 'select count(*) from loans' 2> /dev/null || echo 0; }

start_in today
tf today apply -input=false -auto-approve > /tmp/r/today.log 2>&1 || { echo "The rehearsal could not be set up:"; tail -n 5 /tmp/r/today.log; exit 1; }
psql -d library -v ON_ERROR_STOP=1 -qf /opt/records.sql
original=$(database)
start_in infra
intact() { [ "$(database)" = "$original" ] && [ "$(loans)" = 4213 ]; }
