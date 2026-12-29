# Head office runs this again and again while the lab is up, so it must be safe
# to run any number of times.
set -e

# The certificate that signs the server certificates has a lifetime of its own.
# When less than 30 days are left, sign it again with the root, keeping its key.
if ! openssl x509 -in /public/issuing.pem -noout -checkend $((30 * 86400)) > /dev/null; then
    ca issuing
fi

# Head office sends the signing certificate along with its own, so the files it
# serves have to hold the current one.
for name in sales prices; do
    ca publish "$name"
done
