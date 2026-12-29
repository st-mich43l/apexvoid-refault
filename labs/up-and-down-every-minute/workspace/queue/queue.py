"""The message queue the shop uses. It delivers each message until it is told
that the message has been handled. It is not yours to change."""

import json
import os
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

LEASE = float(os.environ.get("LEASE_SECONDS", "55"))
queues = {}  # name -> {id: message}, oldest first
lock = threading.Lock()


def log(text):
    print(f"{time.strftime('%H:%M:%S')} {text}", flush=True)


class Handler(BaseHTTPRequestHandler):
    def reply(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):  # /queues/<name>
        parts = self.path.strip("/").split("/")
        if len(parts) != 2 or parts[0] != "queues":
            return self.reply(200, {"status": "ok"})
        with lock:
            now = time.monotonic()
            messages = [
                {"id": key, "attempts": m["attempts"], "in_flight": m["visible"] > now, "body": m["body"]}
                for key, m in queues.get(parts[1], {}).items()
            ]
        self.reply(200, {"messages": messages})

    def do_POST(self):  # /queues/<name>/publish, pull, ack or nack
        _, name, action = self.path.strip("/").split("/")
        request = json.loads(self.rfile.read(int(self.headers["Content-Length"])) or b"{}")
        delivered = []
        with lock:
            queue = queues.setdefault(name, {})
            now = time.monotonic()
            if action == "publish":
                queue[request["id"]] = {"body": request["body"], "attempts": 0, "visible": now}
                log(f"published {name} {request['id']}")
            elif action == "pull":
                for key, message in queue.items():
                    if message["visible"] <= now and len(delivered) < request.get("max", 10):
                        message["attempts"] += 1
                        message["visible"] = now + LEASE
                        delivered.append({"id": key, "attempts": message["attempts"], "body": message["body"]})
                        log(f"delivered {name} {key} (attempt {message['attempts']})")
            elif action == "ack":
                queue.pop(request["id"], None)
            elif action == "nack" and request["id"] in queue:
                queue[request["id"]]["visible"] = now + 1
        self.reply(200, {"messages": delivered})

    def log_message(self, *args):
        pass


log(f"a delivered message that is not acknowledged is delivered again after {LEASE:.0f} seconds")
ThreadingHTTPServer(("", 8100), Handler).serve_forever()
