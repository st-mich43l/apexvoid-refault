# Runs once, when the lab's disks are empty: it makes the certificates the shop
# has been using for the last year. Every key is made here and stays here.
# It is not part of your work.
set -eu

day() { date -u -d "@$(($(date -u +%s) + $1 * 86400))" +%Y%m%d000000Z; }

new_request() { # key-file request-file name
    openssl req -new -newkey rsa:2048 -nodes -keyout "$1" -out "$2" -subj "/O=Marigold Bakeries/CN=$3" 2> /dev/null
}
sign() { # request out from to extensions signer-args...
    request=$1 out=$2 from=$3 to=$4 extensions=$5
    shift 5
    printf '%b' "$extensions" > /tmp/extensions
    openssl x509 -req -in "$request" -out "$out" -not_before "$from" -not_after "$to" \
        -set_serial "0x$(openssl rand -hex 8)" -extfile /tmp/extensions "$@" 2> /dev/null
}

ca_extensions='basicConstraints=critical,CA:TRUE\nkeyUsage=critical,keyCertSign,cRLSign\nsubjectKeyIdentifier=hash\nauthorityKeyIdentifier=keyid\n'

new_request /vault/root.key /tmp/root.csr "Marigold Root CA"
sign /tmp/root.csr /public/root.pem "$(day -700)" "$(day 3000)" "$ca_extensions" -signkey /vault/root.key

new_request /vault/issuing.key /vault/issuing.csr "Marigold Issuing CA"
sign /vault/issuing.csr /public/issuing.pem "$(day -365)" "$(day 0)" "$ca_extensions" \
    -CA /public/root.pem -CAkey /vault/root.key

for name in sales prices; do
    new_request "/keys/$name.key" "/vault/$name.csr" head-office
    sign "/vault/$name.csr" "/public/$name.pem" "$(day -90)" "$(day 275)" \
        'basicConstraints=CA:FALSE\nextendedKeyUsage=serverAuth\nsubjectAltName=DNS:head-office\nauthorityKeyIdentifier=keyid\n' \
        -CA /public/issuing.pem -CAkey /vault/issuing.key
    cat "/public/$name.pem" /public/issuing.pem > "/public/$name.chain.pem"
done
