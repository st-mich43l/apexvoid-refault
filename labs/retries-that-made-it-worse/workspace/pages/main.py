"""Book pages. The count on each page comes from the counts service."""

import json
import logging
import os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import client


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if not self.path.startswith("/books/"):
            return self.reply(404, {"detail": "not found"})
        book = self.path.removeprefix("/books/")
        self.reply(200, {"book": book, "title": book.replace("-", " ").title(), "readers": client.readers(book)})

    def reply(self, status, body):
        content = json.dumps(body).encode()
        try:
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(content)))
            self.end_headers()
            self.wfile.write(content)
        except OSError:
            pass  # The visitor closed the page.

    def log_message(self, *args):
        pass


class Server(ThreadingHTTPServer):
    daemon_threads = True
    request_queue_size = 256


if __name__ == "__main__":
    logging.basicConfig(format="%(asctime)s %(message)s", datefmt="%H:%M:%S")
    Server(("0.0.0.0", int(os.environ["PORT"])), Handler).serve_forever()
