Marigold Bakeries has forty shops. Every till sends each sale to head office and fetches the day's prices from it, over TLS.

Since midnight, **every till shows OFFLINE**. Head office is up, its health looks normal, and nothing was deployed. Shops open in two hours.

Get the tills trading again without making them any less careful, and make sure that this is noticed weeks ahead next time.

## What you have

- `head-office`: the sales service and the price list, each with its own server certificate.
- `tills`: plays a till. See `refault logs tills`.
- `ca`: where the company's certificates are made. `refault shell` opens it, and `ca` is the tool.
- `monitor`: checks certificates and raises an alert. It has never raised one.

Your files are in your workspace:

- `ca/renew.sh` runs again and again in `ca`. Your work on the certificates goes here.
- `monitor/check_certs.sh` is what the monitor runs.
- `tills/` holds the till's program and settings. Shops cannot be visited, so the certificate a till trusts stays as it is.

`base/` builds the lab and made the certificates the company has used all year. There is nothing in it to fix.

## What must be true when you finish

- A till reaches both services, and will still be able to in a month.
- A till still refuses a server with a certificate it cannot verify, one that has expired, or one made out to another machine.
- Renewing the server certificates the usual way, `ca server sales` then `ca publish sales`, leaves the tills working.
- `check_certs.sh FILE...` exits with status 1 when any certificate in any of the files expires within `$WARN_DAYS` days, and 0 otherwise.
