sh /admin/renew.sh > /tmp/renew.log 2>&1 || { echo "ca/renew.sh failed:"; tail -n 5 /tmp/renew.log; exit 1; }
python3 /harness.py renewed
