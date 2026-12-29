"""The platform: it holds every build, and sends each request to a build as the
routes file says. It is not yours."""

import json
import random
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs, urlparse

ROUTES = Path("/live/routes.json")

# In the order they were built. The tag is whatever the person building chose.
BUILDS = [
    {"id": "3b9f", "service": "seats", "version": "v40", "environment": "production", "tag": "release"},
    {"id": "5e2d", "service": "seats", "version": "v41", "environment": "staging", "tag": "candidate"},
    {"id": "c07a", "service": "seats", "version": "v41", "environment": "production", "tag": "release"},
    {"id": "9c41", "service": "seats", "version": "v42", "environment": "staging", "tag": "candidate"},
    {"id": "e8b6", "service": "seats", "version": "v42", "environment": "production", "tag": "release"},
]
lock = threading.Lock()


def can_serve(build_id):
    return any(b["id"] == build_id and b["environment"] == "production" for b in BUILDS)


def routes():
    """Reads the file on every request, so a change to it works at once."""
    try:
        table = json.loads(ROUTES.read_text())
        if table and sum(table.values()) == 100:
            return table
    except (OSError, ValueError, TypeError, AttributeError):
        pass
    return {}


class Handler(BaseHTTPRequestHandler):
    def reply(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def serve(self, build_id):
        if can_serve(build_id):
            return 200, {"seats_free": 112, "build": build_id}
        print(f"401 build {build_id}: it has no access to the production seat store", flush=True)
        return 401, {"error": "unauthorized", "build": build_id}

    def do_GET(self):
        url = urlparse(self.path)
        parts = url.path.strip("/").split("/")
        if parts == ["builds"]:
            wanted = parse_qs(url.query).get("environment")
            return self.reply(200, {"builds": [b for b in BUILDS if not wanted or b["environment"] in wanted]})
        if len(parts) == 3 and parts[0] == "builds" and parts[2] == "ping":
            return self.reply(*self.serve(parts[1]))
        if parts == ["routes"]:
            return self.reply(200, routes())
        if parts == ["seats"]:
            table = routes()
            if not table:
                return self.reply(503, {"error": "no usable routes"})
            build = random.choices(list(table), weights=list(table.values()))[0]
            return self.reply(*self.serve(build))
        self.reply(404, {"error": "not found"})

    def do_PUT(self):
        if self.path != "/routes":
            return self.reply(404, {"error": "not found"})
        table = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        known = {b["id"] for b in BUILDS}
        if not isinstance(table, dict) or not set(table) <= known or sum(table.values()) != 100:
            return self.reply(400, {"error": "routes must name known builds and add up to 100"})
        with lock:
            # Written in place, so the file stays yours to edit.
            ROUTES.write_text(json.dumps(table) + "\n")
        print(f"routes set to {table}", flush=True)
        self.reply(200, table)

    def log_message(self, *args):
        pass


if __name__ == "__main__":
    print(f"platform ready with {len(BUILDS)} builds, routes {routes()}", flush=True)
    ThreadingHTTPServer(("0.0.0.0", 8000), Handler).serve_forever()
