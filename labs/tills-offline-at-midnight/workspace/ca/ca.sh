# The shop's tool for its certificates. Run `ca` without arguments for help.
set -eu

usage() {
    cat <<'HELP'
ca show FILE...        Print who each certificate in the files is, who signed it, and its dates
ca server NAME         Sign a new server certificate for NAME (sales or prices): /public/NAME.pem
ca issuing [new-key]   Sign a new issuing certificate with the root: /public/issuing.pem.
                       With new-key it gets a new key first
ca publish NAME        Put /public/NAME.pem and /public/issuing.pem together in the
                       file head office serves: /public/NAME.chain.pem
HELP
}

work=$(mktemp -d)

sign() { # request out days extensions signer-args...
    request=$1 out=$2 days=$3 extensions=$4
    shift 4
    printf '%b' "$extensions" > "$work/extensions"
    openssl x509 -req -in "$request" -out "$work/out" -days "$days" \
        -set_serial "0x$(openssl rand -hex 8)" -extfile "$work/extensions" "$@" 2> /dev/null
    replace "$work/out" "$out"
}

# In one step, so that nothing ever reads half a file.
replace() {
    cp "$1" "$2.new.$$"
    mv "$2.new.$$" "$2"
}

name() {
    case "${1:-}" in
        sales | prices) echo "$1" ;;
        *) echo "NAME is sales or prices" >&2; exit 2 ;;
    esac
}

case "${1:-}" in
    show)
        shift
        for file in "$@"; do
            awk -v out="$work/cert" '/BEGIN CERTIFICATE/ { n++ } n { print > (out n) }' "$file"
            n=1
            while [ -f "$work/cert$n" ]; do
                echo "== $file, certificate $n"
                openssl x509 -in "$work/cert$n" -noout -subject -issuer -startdate -enddate
                n=$((n + 1))
            done
            for i in $(seq 1 $((n - 1))); do : > "$work/cert$i"; rm "$work/cert$i"; done
        done
        ;;
    server)
        n=$(name "${2:-}")
        sign "/vault/$n.csr" "/public/$n.pem" 90 \
            'basicConstraints=CA:FALSE\nextendedKeyUsage=serverAuth\nsubjectAltName=DNS:head-office\nauthorityKeyIdentifier=keyid\n' \
            -CA /public/issuing.pem -CAkey /vault/issuing.key
        ;;
    issuing)
        if [ "${2:-}" = new-key ]; then
            openssl req -new -newkey rsa:2048 -nodes -keyout "$work/key" -out "$work/csr" \
                -subj "/O=Marigold Bakeries/CN=Marigold Issuing CA" 2> /dev/null
            replace "$work/key" /vault/issuing.key
            replace "$work/csr" /vault/issuing.csr
        fi
        sign /vault/issuing.csr /public/issuing.pem 730 \
            'basicConstraints=critical,CA:TRUE\nkeyUsage=critical,keyCertSign,cRLSign\nsubjectKeyIdentifier=hash\nauthorityKeyIdentifier=keyid\n' \
            -CA /public/root.pem -CAkey /vault/root.key
        ;;
    publish)
        n=$(name "${2:-}")
        cat "/public/$n.pem" /public/issuing.pem > "$work/chain"
        replace "$work/chain" "/public/$n.chain.pem"
        ;;
    *)
        usage
        ;;
esac
