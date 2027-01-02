# Runs a Go drill in /work and reports in the lines internal/drill reads. Each
# test runs by itself, so that one that crashes does not hide the others.
# Exit 0: every test passed. 1: some did not. 3: the program does not build.
test -r /work/.refault || exit 70
# The compiled standard library is read-only, and Go writes to its cache. Links
# to it take a little of /tmp; a copy would take all of it.
mkdir /tmp/gocache && cp -rs /opt/gocache/. /tmp/gocache/ || exit 70
export GOCACHE=/tmp/gocache GORACE=atexit_sleep_ms=0
cd /work || exit 70
echo "@refault build"
timeout -s KILL 75 go test -c -race -o /tmp/drill.test . 2>&1 || exit 3
names=$(/tmp/drill.test -test.list '^Test') || { printf '%s\n' "$names"; exit 3; }
echo "@refault test"
status=0
for name in $names; do
  printf '\n@refault case %s\n' "$name"
  /tmp/drill.test -test.run "^$name\$" -test.v -test.timeout 5s 2>&1
  code=$?
  [ "$code" -eq 0 ] || status=1
  printf '\n@refault end %s %d\n' "$name" "$code"
done
printf '\n@refault done\n'
exit "$status"
