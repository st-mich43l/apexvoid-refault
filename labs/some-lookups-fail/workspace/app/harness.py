"""Used by the checks, which start a second, private copy of the service with
fare servers and a machine of their own. Nothing here needs changing."""

import json
import os
import socket
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from datetime import datetime
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs, urlparse

NAMES = ["north-1", "north-2", "south-1", "south-2"]
ROUTES = ["north-isles", "north-sound", "south-quay", "south-point"]


class Fail(Exception):
    """The learner's service does not do what the brief asks."""


class Fares:
    def __init__(self, seconds):
        self.seconds, self.asked, self.lock = seconds, {name: 0 for name in NAMES}, threading.Lock()
        fares = self

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self):
                url = urlparse(self.path)
                server, _, route = url.path.strip("/").split("/")
                with fares.lock:
                    fares.asked[server] += 1
                time.sleep(fares.seconds[server])
                sent = int(parse_qs(url.query).get("sent", ["0"])[0])
                data = json.dumps({"pence": 900 + sum(route.encode()) % 700, "sent": sent}).encode()
                self.send_response(200)
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

            def log_message(self, *args):
                pass

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.server.daemon_threads = True
        self.server.handle_error = lambda *args: None
        self.url = f"http://127.0.0.1:{self.server.server_port}"
        threading.Thread(target=self.server.serve_forever, daemon=True).start()


class App:
    def __init__(self, seconds, saved=None):
        self.fares = Fares(seconds)
        self.dir = Path(tempfile.mkdtemp())
        self.clock = self.dir / "offset_ms"
        self.offset = 0
        self.set_clock(0)
        if saved is not None:
            (self.dir / "servers.json").write_text(json.dumps(saved))
        with socket.socket() as probe:
            probe.bind(("127.0.0.1", 0))
            self.port = probe.getsockname()[1]
        env = os.environ | {"LISTEN": f"127.0.0.1:{self.port}", "FARES_URL": self.fares.url,
                            "STATE_DIR": str(self.dir), "CLOCK_FILE": str(self.clock)}
        with (self.dir / "app.log").open("a") as out:
            self.process = subprocess.Popen(["/usr/local/bin/app"], env=env, stdout=out, stderr=out)
        deadline = time.monotonic() + 30
        while self.get("/health")[0] != 200:
            if self.process.poll() is not None or time.monotonic() > deadline:
                raise Fail("The service did not start and answer GET /health.")
            time.sleep(0.05)

    def stop(self):
        self.process.kill()
        self.process.wait()

    def set_clock(self, ms):
        temporary = self.clock.with_suffix(".new")
        temporary.write_text(str(ms))
        temporary.replace(self.clock)
        self.offset = ms

    def get(self, path):
        try:
            with urllib.request.urlopen(f"http://127.0.0.1:{self.port}{path}", timeout=10) as response:
                status, raw = response.status, response.read()
        except urllib.error.HTTPError as error:
            status, raw = error.code, error.read()
        except OSError:
            return 0, None
        try:
            return status, json.loads(raw)
        except ValueError:
            return status, None

    def each_route(self, times):
        """Looks up every route several times. Returns (failed, total)."""
        results = [self.get(f"/fare/{route}")[0] for _ in range(times) for route in ROUTES]
        return sum(status != 200 for status in results), len(results)

    def move_clock(self, by_ms):
        """Changes the machine's time while lookups of each region are waiting for an answer."""
        for region in ("north", "south"):
            before = sum(n for name, n in self.fares.asked.items() if name.startswith(region))
            results = []
            threads = [threading.Thread(target=lambda: results.append(self.get(f"/fare/{region}-quay")[0])) for _ in range(6)]
            for thread in threads:
                thread.start()
            deadline = time.monotonic() + 3
            while (sum(n for name, n in self.fares.asked.items() if name.startswith(region)) < before + 6
                   and time.monotonic() < deadline):
                time.sleep(0.005)
            self.set_clock(self.offset + by_ms)
            for thread in threads:
                thread.join()

    def averages(self):
        status, body = self.get("/servers")
        if status != 200 or not isinstance(body, list):
            raise Fail("GET /servers no longer answers with the list of servers.")
        return {server["name"]: server["average_ms"] for server in body}


def all_answered(app, when):
    failed, total = app.each_route(3)
    if failed:
        raise Fail(f"{failed} of {total} lookups failed {when}.")


def times_true(app, seconds, when):
    for name, average in app.averages().items():
        real = seconds[name] * 1000
        if not real * 0.5 <= average <= real + 200:
            raise Fail(f"{when}GET /servers says {name} takes {average:.0f} ms. It takes about {real:.0f} ms.")


def quoted_now(app):
    status, body = app.get("/fare/north-isles")
    try:
        quoted = datetime.fromisoformat(body["quoted_at"]).timestamp()
    except (TypeError, KeyError, ValueError):
        raise Fail("A fare answer no longer carries quoted_at.")
    if abs(quoted - (time.time() + app.offset / 1000)) > 60:
        raise Fail("The quoted_at of a fare no longer shows the date and time of the machine the service runs on.")


# The four checks.

SLOW = {"north-1": 0.3, "north-2": 0.45, "south-1": 0.2, "south-2": 0.35}


def lookups():
    app = App(SLOW)
    app.set_clock(1000)
    all_answered(app, "before anything had happened")
    app.move_clock(-1000)
    all_answered(app, "after the same thing happened as on the live machine")
    app.move_clock(-1000)
    all_answered(app, "after it happened a second time")


def measured():
    app = App(SLOW)
    app.set_clock(1000)
    all_answered(app, "before anything had happened")
    times_true(app, SLOW, "")
    for by_ms, when in ((-1000, "After the machine's time moved back, "), (3_600_000, "After the machine's time moved forward, ")):
        app.move_clock(by_ms)
        app.each_route(2)
        times_true(app, SLOW, when)
        quoted_now(app)


def saved():
    app = App(SLOW, saved={"north-1": -750.0, "north-2": -1.5, "south-1": -3600000.0, "south-2": -20.0})
    failed, total = app.each_route(10)
    if failed:
        raise Fail(f"Started with negative numbers in its saved averages, the service failed {failed} of {total} lookups.")
    for name, average in app.averages().items():
        if average < 0:
            raise Fail(f"Long after starting from bad saved averages, GET /servers still says {name} takes {average:.0f} ms.")


def quicker():
    seconds = {"north-1": 0.3, "north-2": 0.04, "south-1": 0.04, "south-2": 0.3}
    app = App(seconds)
    app.set_clock(1000)
    app.each_route(3)
    app.move_clock(-1000)
    before = dict(app.fares.asked)
    failed, total = app.each_route(10)
    if failed:
        raise Fail(f"{failed} of {total} lookups failed after the same thing happened as on the live machine.")
    for quick, slow in (("north-2", "north-1"), ("south-1", "south-2")):
        to_quick, to_slow = app.fares.asked[quick] - before[quick], app.fares.asked[slow] - before[slow]
        if to_quick < 0.85 * (to_quick + to_slow):
            raise Fail(f"Only {to_quick} of {to_quick + to_slow} lookups went to {quick}, which answers much sooner than {slow}.")


def run(check):
    """Exit 0 is a pass, 1 a fail, and 2 means the lab itself is broken."""
    try:
        {"lookups": lookups, "measured": measured, "saved": saved, "quicker": quicker}[check]()
    except Fail as failure:
        print(str(failure)[0].upper() + str(failure)[1:])
        sys.exit(1)


if __name__ == "__main__":
    run(sys.argv[1])
