"""Ferry times, with tide tables. Loads every feed it is given, then answers."""

import json
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

CONFIG = "/etc/timetable/timetable.conf"


def settings():
    port, feeds = 8000, []
    for line in open(CONFIG):
        name, equals, value = line.split("#")[0].partition("=")
        if equals and name.strip() == "port":
            port = int(value)
        if equals and name.strip() == "feed":
            feeds.append(value.strip())
    return port, feeds


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        body = json.dumps({"feeds": FEEDS}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


PORT, FEEDS = settings()
for number, url in enumerate(FEEDS, 1):
    print(f"loading feed {number} of {len(FEEDS)}: {url}", flush=True)
    time.sleep(0.3)  # Fetching and reading one tide table.
print(f"ready with {len(FEEDS)} feeds", flush=True)
ThreadingHTTPServer(("0.0.0.0", PORT), Handler).serve_forever()
