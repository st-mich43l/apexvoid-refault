# Someone tidies up again, and renames the module.
. /opt/rehearse.sh
apply_change && intact || { echo "Your change does not yet apply with the records kept."; exit 1; }
find /tmp/r/infra -name '*.tf' -exec sed -i -E 's/module "records"/module "lending"/; s/module\.records([.[:space:]]|$)/module.lending\1/g' {} +
grep -rq 'module "lending"' /tmp/r/infra || { echo "The records module was not found in your files."; exit 1; }
start_in infra
if apply_change; then
  if intact; then
    echo "apply.sh applied a later change that the check expected it to stop."
  else
    echo "A later change to the names was applied, and the records are gone."
  fi
  exit 1
fi
intact || { echo "apply.sh reported a failure, but the records are already gone."; exit 1; }
