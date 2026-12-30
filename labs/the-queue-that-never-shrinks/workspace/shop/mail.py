"""The mail service. It belongs to another team."""

import json
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class Mail(ThreadingHTTPServer):
    daemon_threads = True

    def __init__(self, port, delay_ms, chatty=False):
        super().__init__(("0.0.0.0", port), Handler)
        self.delay = delay_ms / 1000
        self.chatty = chatty
        self.lock = threading.Lock()
        self.keys = set()
        self.sent = {}  # order -> confirmations sent

    # The checks replace these two, to stop a sender at an awkward moment.
    def before_sending(self, request):
        return False

    def after_sending(self, request):
        return False

    def stats(self):
        with self.lock:
            return {
                "orders": len(self.sent),
                "confirmations": sum(self.sent.values()),
                "more_than_once": sum(1 for n in self.sent.values() if n > 1),
                "milliseconds_each": round(self.delay * 1000),
            }


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def answer(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        self.answer(200, self.server.stats())

    def do_POST(self):
        order = json.loads(self.rfile.read(int(self.headers["Content-Length"])))["order"]
        key = self.headers.get("Idempotency-Key")
        if self.server.before_sending(self):
            return
        time.sleep(self.server.delay)
        with self.server.lock:
            if key is None or key not in self.server.keys:
                if key is not None:
                    self.server.keys.add(key)
                self.server.sent[order] = self.server.sent.get(order, 0) + 1
        if self.server.after_sending(self):
            return
        self.answer(200, {"order": order})


def report(mail):
    while True:
        time.sleep(10)
        s = mail.stats()
        print(
            f"{s['confirmations']} confirmations sent for {s['orders']} orders, "
            f"{s['more_than_once']} orders more than once, "
            f"{s['milliseconds_each']} ms each",
            flush=True,
        )


if __name__ == "__main__":
    service = Mail(8000, int(sys.argv[1]) if len(sys.argv) > 1 else 50)
    threading.Thread(target=report, args=(service,), daemon=True).start()
    service.serve_forever()
