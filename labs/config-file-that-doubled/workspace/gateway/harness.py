"""Used by the checks, which start a second, private copy of your gateway with
files of their own. Nothing here needs changing."""

import json
import os
import socket
import subprocess
import sys
import tempfile
import time
import traceback
import urllib.error
import urllib.request
from pathlib import Path


class Fail(Exception):
    """The learner's gateway does not do what the brief asks."""


def names(count):
    return [f"signal_{number}" for number in range(count)]


class Gateway:
    def __init__(self):
        self.folder = Path(tempfile.mkdtemp())
        self.rules = self.folder / "signals.json"
        self.state = self.folder / "state"
        self.state.mkdir()
        self.output = self.folder / "gateway.log"
        with socket.socket() as probe:
            probe.bind(("127.0.0.1", 0))
            self.port = probe.getsockname()[1]
        self.process = None

    def publish(self, version, signals=None, text=None):
        """Replaces the rules file the way the publisher does, in one step."""
        if text is None:
            text = json.dumps({"version": version, "signals": [{"name": n, "weight": 1} for n in signals]})
        fresh = self.folder / "signals.json.new"
        fresh.write_text(text)
        fresh.replace(self.rules)

    def start(self):
        env = os.environ | {
            "LISTEN": f"127.0.0.1:{self.port}",
            "RULES_FILE": str(self.rules),
            "STATE_DIR": str(self.state),
            "RELOAD_INTERVAL": "100ms",
        }
        with self.output.open("a") as out:
            self.process = subprocess.Popen(["/usr/local/bin/gateway"], env=env, stdout=out, stderr=out)
        return wait(lambda: not self.alive() or self.get("/health")[0] == 200, 30) and self.alive()

    def stop(self):
        if self.process:
            self.process.kill()
            self.process.wait()

    def alive(self):
        return self.process.poll() is None

    def log(self):
        return self.output.read_text()

    def get(self, path):
        """Returns (status, JSON body). Status 0 means there was no HTTP answer."""
        try:
            with urllib.request.urlopen(f"http://127.0.0.1:{self.port}{path}", timeout=5) as response:
                status, raw = response.status, response.read()
        except urllib.error.HTTPError as error:
            status, raw = error.code, error.read()
        except OSError:
            return 0, None
        try:
            return status, json.loads(raw)
        except ValueError:
            return status, None

    def in_use(self):
        """The version and signal count that unlocks are being answered with."""
        status, body = self.get("/unlock?rider=check")
        if status != 200 or not isinstance(body, dict):
            return None
        return body.get("rules"), body.get("signals")

    def uses(self, version, count, seconds=10):
        return wait(lambda: self.in_use() == (version, count), seconds)

    def settle(self):
        """Gives the gateway time to look at a file it should refuse."""
        if not wait(lambda: not self.alive() or self.get("/health/config")[0] in (503, 404, 0), 10):
            return
        if self.alive() and self.get("/health/config")[0] != 503:
            time.sleep(2)  # No endpoint says when it has looked, so wait for many reloads.


def wait(condition, seconds):
    deadline = time.monotonic() + seconds
    while not condition():
        if time.monotonic() > deadline:
            return False
        time.sleep(0.05)
    return True


def started(version="good-1", count=120):
    """A gateway running happily on a good file."""
    gateway = Gateway()
    gateway.publish(version, names(count))
    if not gateway.start() or not gateway.uses(version, count):
        gateway.stop()
        raise Fail(
            f"Given a good file of {count} signals, the gateway did not answer GET /unlock with "
            f'"rules": "{version}" and "signals": {count}.'
        )
    return gateway


def run(check):
    """Runs one check. Exit 0 is a pass, 1 a fail, and 2 means the lab itself is broken."""
    try:
        check()
    except Fail as failure:
        print(failure)
        sys.exit(1)
    except Exception:
        traceback.print_exc()
        sys.exit(2)
