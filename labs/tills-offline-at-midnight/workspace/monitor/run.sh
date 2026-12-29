# Every hour on the real server; every ten seconds here.
while true; do
    sh /app/check_certs.sh /public/sales.chain.pem /public/prices.chain.pem /public/root.pem
    sleep 10
done
