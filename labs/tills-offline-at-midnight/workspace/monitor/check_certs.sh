# Raises an alert when a certificate is close to expiry: exit status 1 and a line
# that says which. Usage: check_certs.sh FILE...
# It warns when fewer than $WARN_DAYS days are left.
status=0
for file in "$@"; do
    if ! openssl x509 -in "$file" -noout -checkend $((WARN_DAYS * 86400)) > /dev/null; then
        echo "ALERT: $file expires within $WARN_DAYS days"
        status=1
    fi
done
[ "$status" -ne 0 ] || echo "all certificates are fine"
exit "$status"
