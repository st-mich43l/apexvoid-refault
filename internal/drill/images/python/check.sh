# Runs a Python drill in /work and reports in the lines internal/drill reads.
# Exit 0: every test passed. 1: some did not. 3: the program does not load.
test -r /work/.refault || exit 70
echo "@refault build"
timeout -s KILL 75 python /opt/refault/build.py || exit $?
echo "@refault test"
PYTHONPATH=/opt/refault:/work timeout -s KILL 75 python -m pytest -q -s -p no:cacheprovider -p refault_report /work 2>&1
status=$?
# 5: pytest found no test, which a testing drill tells the learner. Any other
# status above 2 means that the tests ended the test program.
case "$status" in
0 | 1 | 2 | 5) printf '\n@refault done\n' ;;
*) printf '\n@refault crashed\n' ;;
esac
exit "$status"
