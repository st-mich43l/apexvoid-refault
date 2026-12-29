# Raises an alert when a certificate is close to expiry: exit status 1 and a line
# that says which. Usage: check_certs.sh FILE...
# It warns when fewer than $WARN_DAYS days are left.
status=0
work=$(mktemp -d)
number=0
for file in "$@"; do
    # A file can hold several certificates, and openssl x509 reads only the first.
    number=$((number + 1))
    awk -v out="$work/$number-" '/BEGIN CERTIFICATE/ { n++ } n { print > (out n) }' "$file"
    found=0
    for certificate in "$work/$number-"*; do
        [ -f "$certificate" ] || continue
        found=1
        if ! openssl x509 -in "$certificate" -noout -checkend $((WARN_DAYS * 86400)) > /dev/null; then
            echo "ALERT: $(openssl x509 -in "$certificate" -noout -subject) in $file expires within $WARN_DAYS days"
            status=1
        fi
    done
    if [ "$found" -eq 0 ]; then
        echo "ALERT: $file holds no certificate"
        status=1
    fi
done
[ "$status" -ne 0 ] || echo "all certificates are fine"
exit "$status"
