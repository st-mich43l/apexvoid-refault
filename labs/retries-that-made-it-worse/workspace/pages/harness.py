"""Used by the checks. They run a private copy of your pages service against a
stand-in for counts that they can break. Nothing here needs changing."""

import json
import os
import socket
import subprocess
import sys
import tempfile
import threading
import time
import traceback
import urllib.error
import urllib.request
from collections import deque
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

READERS = 321


class Fail(Exception):
    """The learner's pages service does not do what the brief asks."""


class Counts(ThreadingHTTPServer):
    """A stand-in for the counts service.

    mode "ok" answers, "fail" answers 503, "fail-once" fails the first call for
    each book, "hang" never answers, and "queue" behaves like the real service:
    one call at a time, 50 a second, dropping the oldest beyond 150 waiting."""

    daemon_threads = True
    request_queue_size = 256

    def __init__(self, mode):
        super().__init__(("127.0.0.1", 0), Answer)
        self.mode = mode
        self.calls = []  # (book, time) of every call received.
        self.lock = threading.Lock()
        self.waiting = deque()
        self.stalled_until = 0.0
        threading.Thread(target=self.serve_forever, daemon=True).start()
        threading.Thread(target=self.work, daemon=True).start()

    def work(self):
        due = time.monotonic()
        while True:
            with self.lock:
                call = self.waiting.popleft() if self.waiting else None
            if call is None:
                time.sleep(0.002)
                continue
            due = max(due + 0.02, time.monotonic() - 0.2, self.stalled_until)
            time.sleep(max(0, due - time.monotonic()))
            call["answer"] = True
            call["done"].set()

    def stall(self, seconds):
        self.stalled_until = time.monotonic() + seconds

    def handle_error(self, request, client_address):
        pass  # Callers that hang up are expected.


class Answer(BaseHTTPRequestHandler):
    def do_GET(self):
        counts, book = self.server, self.path.rsplit("/", 1)[-1]
        with counts.lock:
            earlier = sum(1 for seen, _ in counts.calls if seen == book) if counts.mode == "fail-once" else 0
            counts.calls.append((book, time.monotonic()))
        if counts.mode == "hang":
            time.sleep(60)
            return
        if counts.mode == "queue":
            call = {"done": threading.Event(), "answer": False}
            with counts.lock:
                if len(counts.waiting) >= 150:
                    counts.waiting.popleft()["done"].set()
                counts.waiting.append(call)
            call["done"].wait()
            if not call["answer"]:
                return  # Dropped: the connection closes without an answer.
        failed = counts.mode == "fail" or (counts.mode == "fail-once" and earlier == 0)
        content = json.dumps({"detail": "busy"} if failed else {"book": book, "readers": READERS}).encode()
        self.send_response(503 if failed else 200)
        self.send_header("Content-Length", str(len(content)))
        self.end_headers()
        self.wfile.write(content)

    def log_message(self, *args):
        pass


class Pages:
    """A private copy of your pages service, pointed at a stand-in."""

    def __init__(self, mode):
        self.counts = Counts(mode)
        with socket.socket() as probe:
            probe.bind(("127.0.0.1", 0))
            self.port = probe.getsockname()[1]
        env = os.environ | {"COUNTS_URL": f"http://127.0.0.1:{self.counts.server_port}", "PORT": str(self.port)}
        self.output = tempfile.TemporaryFile()
        self.process = subprocess.Popen([sys.executable, "/app/main.py"], env=env, stdout=self.output, stderr=self.output)
        deadline = time.monotonic() + 30
        while True:
            try:
                urllib.request.urlopen(f"http://127.0.0.1:{self.port}/ready", timeout=2)
            except urllib.error.HTTPError:
                return
            except OSError:
                if self.process.poll() is not None or time.monotonic() > deadline:
                    self.output.seek(0)
                    raise Fail("The pages service did not start:\n" + self.output.read().decode()[-800:])
                time.sleep(0.1)

    def view(self, book, limit=60):
        """Returns (count or None, seconds the page took)."""
        started = time.monotonic()
        try:
            with urllib.request.urlopen(f"http://127.0.0.1:{self.port}/books/{book}", timeout=limit) as response:
                body = json.load(response)
        except TimeoutError:
            raise Fail(f"A book page did not answer within {limit} s.") from None
        except (OSError, ValueError) as error:
            raise Fail(f"A book page should answer 200 with JSON, got {error}.") from None
        if "readers" not in body or "title" not in body:
            raise Fail('A book page has to keep its "title" and "readers" fields.')
        return body["readers"], time.monotonic() - started

    def stop(self):
        self.process.kill()
        self.process.wait()


def run(check):
    """Runs one check. Exit 0 is a pass, 1 a fail, and 2 means the lab itself is broken."""
    try:
        check()
    except Fail as failure:
        print(failure)
        sys.stdout.flush()
        os._exit(1)  # Without waiting for calls that are still hanging.
    except Exception:
        traceback.print_exc()
        os._exit(2)
    sys.stdout.flush()
    os._exit(0)
