"""One of the school's apps. GET /me with a token says who you are signed in as."""

import json
import os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from check_token import check

APP = os.environ["APP"]


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        token = self.headers.get("Authorization", "").removeprefix("Bearer ")
        try:
            status, body = 200, {"signed_in_as": check(token, APP)["sub"]}
        except ValueError as error:
            status, body = 401, {"signed_out": str(error)}
            print(f"refused a token: {error}", flush=True)
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, *args):
        pass


ThreadingHTTPServer(("0.0.0.0", 8000), Handler).serve_forever()
