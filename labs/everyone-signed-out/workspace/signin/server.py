"""The sign-in service.

GET  /keys                the public keys that apps should trust
POST /login {user, app}   a token for that person and app
"""

import json
import pathlib
import shutil
import time
import uuid
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import jwt

import morning

DATA = pathlib.Path("/data")
SESSION_DAYS = 30


def sign(user, app):
    kid = json.loads((DATA / "signing.json").read_text())[app]
    now = int(time.time())
    claims = {"sub": user, "aud": app, "iat": now, "exp": now + SESSION_DAYS * 86400, "jti": uuid.uuid4().hex}
    token = jwt.encode(claims, (DATA / "private" / f"{kid}.pem").read_text(), algorithm="RS256", headers={"kid": kid})
    with (DATA / "issued.jsonl").open("a") as log:
        log.write(json.dumps({"kid": kid, "app": app, "user": user, "exp": claims["exp"]}) + "\n")
    return token


class Handler(BaseHTTPRequestHandler):
    def reply(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        if self.path != "/keys":
            return self.reply(404, {})
        published = json.loads((DATA / "published.json").read_text())
        self.reply(200, {"keys": [entry["jwk"] for entry in published]})

    def do_POST(self):
        if self.path != "/login":
            return self.reply(404, {})
        wanted = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        self.reply(200, {"token": sign(wanted["user"], wanted["app"])})

    def log_message(self, *args):
        pass


if __name__ == "__main__":
    morning.prepare(DATA)
    shutil.copy("/app/signing.json", DATA / "signing.json")
    ThreadingHTTPServer(("0.0.0.0", 8000), Handler).serve_forever()
