"""Used by the checks. There is nothing here to fix."""

import http.server
import os
import ssl
import subprocess
import sys
import tempfile
import threading
import time
from pathlib import Path

WORK = Path(tempfile.mkdtemp())
TILL = "/tills/till.py"
SERVICES = ("sales", "prices")


class Fail(Exception):
    """The shop does not yet do what the brief asks."""


def run(*command, **options):
    return subprocess.run(command, capture_output=True, text=True, timeout=30, **options)


def till(url):
    """What a till says when it calls url: None when it was answered."""
    result = run("python3", TILL, "--once", url)
    return None if result.returncode == 0 else (result.stdout + result.stderr).strip().splitlines()[-1]


def address(name):
    for line in Path("/tills/till.conf").read_text().splitlines():
        key, _, value = line.partition("=")
        if key.strip() == name:
            return value.strip()
    raise Fail(f"tills/till.conf has no address for {name}.")


def reach_head_office(when=""):
    for name in SERVICES:
        for _ in range(3):
            problem = till(address(name))
            if problem is None:
                break
            time.sleep(1)
        if problem is not None:
            raise Fail(f"{when}a till cannot reach the {name} service: {problem}")


# Certificates made for one check, in a folder of their own.

CA = "basicConstraints=critical,CA:TRUE\nkeyUsage=critical,keyCertSign,cRLSign\nsubjectKeyIdentifier=hash\nauthorityKeyIdentifier=keyid\n"


def server_extensions(name):
    return f"basicConstraints=CA:FALSE\nextendedKeyUsage=serverAuth\nsubjectAltName=DNS:{name}\nauthorityKeyIdentifier=keyid\n"


def stamp(days):
    return time.strftime("%Y%m%d%H%M%SZ", time.gmtime(time.time() + days * 86400))


def certificate(label, extensions, signer=None, start=-30, end=365):
    """Returns (certificate file, key file). Without a signer it signs itself."""
    key, request, cert, ext = (WORK / f"{label}.{suffix}" for suffix in ("key", "csr", "pem", "ext"))
    run("openssl", "req", "-new", "-newkey", "rsa:2048", "-nodes", "-keyout", str(key), "-out", str(request),
        "-subj", f"/O=Check/CN={label}", check=True)
    ext.write_text(extensions)
    by = ["-signkey", str(key)] if signer is None else ["-CA", str(signer[0]), "-CAkey", str(signer[1])]
    run("openssl", "x509", "-req", "-in", str(request), "-out", str(cert), "-not_before", stamp(start),
        "-not_after", stamp(end), "-set_serial", f"0x{os.urandom(8).hex()}", "-extfile", str(ext), *by, check=True)
    return cert, key


def bundle(label, *certificates):
    path = WORK / f"{label}.bundle.pem"
    path.write_text("".join(Path(cert).read_text() for cert in certificates))
    return path


def answers_till(chain, key):
    """Whether a till accepts a server that shows this chain."""

    class Handler(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            self.send_response(200)
            self.send_header("Content-Length", "2")
            self.end_headers()
            self.wfile.write(b"ok")

        def log_message(self, *args):
            pass

    context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    context.load_cert_chain(chain, key)
    server = http.server.ThreadingHTTPServer(("", 0), Handler)
    server.socket = context.wrap_socket(server.socket, server_side=True)
    server.handle_error = lambda *args: None
    threading.Thread(target=server.serve_forever, daemon=True).start()
    try:
        return till(f"https://ca:{server.server_port}/") is None
    finally:
        server.shutdown()
        server.server_close()


# The four checks.


def trade():
    reach_head_office()
    soon = str(int(time.time()) + 30 * 86400)
    for name in SERVICES:
        chain = f"/public/{name}.chain.pem"
        verified = run("openssl", "verify", "-attime", soon, "-CAfile", "/public/root.pem", "-untrusted", chain, chain)
        if verified.returncode != 0:
            raise Fail(f"The tills reach the {name} service now, but would be refused again within 30 days.")


def strict():
    reach_head_office()
    root = ("/public/root.pem", "/vault/root.key")
    issuing = certificate("check-issuing", CA, root)
    stranger_root = certificate("stranger-root", CA)
    cases = [("a certificate it signed itself", certificate("self", server_extensions("ca")), None)]
    cases.append(("a certificate from a company nobody here trusts",
                  certificate("stranger", server_extensions("ca"), stranger_root), stranger_root))
    cases.append(("a certificate that ran out yesterday",
                  certificate("old", server_extensions("ca"), issuing, start=-60, end=-1), issuing))
    cases.append(("a certificate made out to another machine",
                  certificate("other", server_extensions("somewhere-else"), issuing), issuing))
    for description, (cert, key), signer in cases:
        chain = cert if signer is None else bundle(cert.stem, cert, signer[0])
        if answers_till(chain, key):
            raise Fail(f"A till accepted a server with {description}. A till must refuse it.")


def renewed():
    # An ordinary renewal of head office's server certificates, with the shop's own tool.
    for name in SERVICES:
        for action in ("server", "publish"):
            done = run("ca", action, name)
            if done.returncode != 0:
                raise Fail(f"`ca {action} {name}` failed: {done.stderr.strip()}")
    reach_head_office("After an ordinary renewal of the server certificates, ")


def monitor():
    def alerts(*files):
        result = run("sh", "/monitor/check_certs.sh", *map(str, files), env=os.environ | {"WARN_DAYS": "30"})
        return result.returncode != 0

    def chain(label, root_days=900, issuing_days=400, server_days=200):
        root = certificate(f"{label}-root", CA, end=root_days)
        issuing = certificate(f"{label}-issuing", CA, root, end=issuing_days)
        server = certificate(f"{label}-server", server_extensions("shop"), issuing, end=server_days)
        return bundle(label, server[0], issuing[0]), root[0]

    good, good_root = chain("good")
    other, other_root = chain("other")
    if alerts(good, other, good_root, other_root):
        raise Fail("With nothing close to expiry, the monitor raised an alert.")
    for label, days in (("first", {"server_days": 5}), ("second", {"issuing_days": 5}), ("third", {"root_days": 5})):
        files, root = chain(label, **days)
        if not alerts(good, files, good_root, root):
            raise Fail("One of the certificates the monitor was given expires in 5 days, and it raised no alert.")


if __name__ == "__main__":
    try:
        {"trade": trade, "strict": strict, "renewed": renewed, "monitor": monitor}[sys.argv[1]]()
    except Fail as failure:
        print(str(failure)[0].upper() + str(failure)[1:])
        sys.exit(1)
