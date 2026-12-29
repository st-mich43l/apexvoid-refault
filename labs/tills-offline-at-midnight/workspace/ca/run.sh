if [ ! -f /vault/ready ]; then
    sh /first-start.sh || exit 1
    : > /vault/ready
fi
while true; do
    sh /admin/renew.sh || echo "renew.sh failed with status $?"
    sleep 5
done
