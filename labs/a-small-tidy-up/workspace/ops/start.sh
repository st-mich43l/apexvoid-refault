# Sets up what runs today, once, and then waits for you.
set -eu
if [ ! -f /state/live.tfstate ]; then
  mkdir -p /tmp/today && cp /opt/today/main.tf /tmp/today/
  export TF_DATA_DIR=/data/today
  tofu -chdir=/tmp/today init -input=false
  TF_VAR_db_host=db tofu -chdir=/tmp/today apply -input=false -auto-approve
  PGPASSWORD=lab psql -h db -U postgres -d library -v ON_ERROR_STOP=1 -qf /opt/records.sql
fi
TF_DATA_DIR=/data/live tofu -chdir=/work/infra init -input=false -lockfile=readonly
touch /tmp/ready
exec sleep infinity
