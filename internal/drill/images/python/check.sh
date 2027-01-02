# Runs a Python drill in /work and reports in the lines internal/drill reads.
# Exit 0: every test passed. 1: some did not. 3: the program does not load.
test -r /work/.refault || exit 70
echo "@refault build"
timeout -s KILL 75 python /opt/refault/build.py || exit $?
echo "@refault test"
PYTHONPATH=/opt/refault:/work timeout -s KILL 75 python -m pytest -q -s -p no:cacheprovider -p refault_report /work 2>&1
status=$?
[ "$status" -le 2 ] || exit "$status"
printf '\n@refault done\n'
exit "$status"
