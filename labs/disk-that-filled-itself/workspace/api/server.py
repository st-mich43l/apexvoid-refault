"""Hollin's document API. Documents are saved on the server's data disk."""

import json
import os
import re
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from history import prepare

DATA = Path("/data")
DOCUMENTS = DATA / "documents"
VALID = re.compile(r"/documents/([a-z0-9-]{1,64})")


class Handler(BaseHTTPRequestHandler):
    def reply(self, status, body=b"", content_type="application/json"):
        if isinstance(body, dict):
            body = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def document(self):
        found = VALID.fullmatch(self.path)
        return DOCUMENTS / found[1] if found else None

    def do_GET(self):
        if self.path == "/health":
            return self.reply(200, {"status": "ok"})
        path = self.document()
        if path is None or not path.is_file():
            return self.reply(404, {"detail": "not found"})
        self.reply(200, path.read_bytes(), "application/octet-stream")

    def do_PUT(self):
        path = self.document()
        if path is None:
            return self.reply(404, {"detail": "not found"})
        content = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        partial = path.with_name(f".{path.name}.{os.getpid()}.partial")
        try:
            partial.write_bytes(content)
            partial.replace(path)
        except OSError as error:
            partial.unlink(missing_ok=True)
            print(f"could not save {path.name}: {error.strerror}")
            return self.reply(507, {"detail": error.strerror})
        self.reply(201, {"saved": path.name})

    def log_message(self, *args):
        pass  # Only failures are worth a line.


if __name__ == "__main__":
    prepare(DOCUMENTS)
    ThreadingHTTPServer(("0.0.0.0", 8000), Handler).serve_forever()
