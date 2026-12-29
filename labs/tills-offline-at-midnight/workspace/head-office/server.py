"""Head office: the sales service on 8443 and the price list on 8444."""

import json
import ssl
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

PRICES = {"sourdough": 450, "rye": 420, "cinnamon bun": 280}


class Handler(BaseHTTPRequestHandler):
    def reply(self, body):
        data = json.dumps(body).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        self.reply(PRICES)

    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length", 0)))
        self.reply({"received": True})

    def log_message(self, *args):
        pass


class Server(ThreadingHTTPServer):
    daemon_threads = True

    def __init__(self, port, name):
        self.name = name
        super().__init__(("", port), Handler)

    # The files are read for every connection, so a change takes effect at once.
    def finish_request(self, request, client_address):
        try:
            context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
            context.load_cert_chain(f"/public/{self.name}.chain.pem", f"/keys/{self.name}.key")
            request.settimeout(5)
            with context.wrap_socket(request, server_side=True) as connection:
                super().finish_request(connection, client_address)
        except (OSError, ssl.SSLError) as error:
            print(f"{self.name}: connection from {client_address[0]} failed: {error}", flush=True)


for port, name in ((8443, "sales"), (8444, "prices")):
    server = Server(port, name)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    print(f"{name} listening on {port}", flush=True)
threading.Event().wait()
