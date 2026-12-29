"""The fare servers of both regions. They are not yours."""

import json
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

SECONDS = {"north-1": 0.25, "north-2": 0.32, "south-1": 0.002, "south-2": 0.012}
busy = {"north": 0, "south": 0}
lock = threading.Lock()


class Handler(BaseHTTPRequestHandler):
    def reply(self, body):
        data = json.dumps(body).encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        url = urlparse(self.path)
        if url.path == "/busy":
            return self.reply(busy)
        server, _, route = url.path.strip("/").split("/")
        region = server.split("-")[0]
        with lock:
            busy[region] += 1
        time.sleep(SECONDS[server])
        with lock:
            busy[region] -= 1
        sent = int(parse_qs(url.query).get("sent", ["0"])[0])
        self.reply({"pence": 900 + sum(route.encode()) % 700, "sent": sent})

    def log_message(self, *args):
        pass


print("fare servers ready: " + ", ".join(SECONDS), flush=True)
ThreadingHTTPServer(("0.0.0.0", 8200), Handler).serve_forever()
