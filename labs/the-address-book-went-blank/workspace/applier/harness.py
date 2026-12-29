"""Used by the checks, which run private copies of your program against a store
of their own. Nothing here needs changing."""

import json
import os
import subprocess
import sys
import tempfile
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

NAMES = ["api", "api-v6", "uploads"]


class Fail(Exception):
    """The learner's program does not do what the brief asks."""


class Store:
    """Behaves like the live store. The checks can hold one request of one worker."""

    def __init__(self):
        self.plans, self.locks, self.number = {}, {}, 0
        self.records = {name: {"plan": 0, "revision": 0} for name in NAMES}
        self.fail_writes, self.wrong = set(), []
        self.lock = threading.Lock()
        self.holding = None  # (worker, "lock" or "write"), then the held worker's name
        self.held, self.go, self.stalled = threading.Event(), threading.Event(), None
        store = self

        class Handler(BaseHTTPRequestHandler):
            def reply(self, status, body=None):
                data = json.dumps(body).encode()
                self.send_response(status)
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

            def handle_any(self):
                url = urlparse(self.path)
                parts = url.path.strip("/").split("/")
                length = int(self.headers.get("Content-Length", 0))
                request = json.loads(self.rfile.read(length) or b"{}")
                kind = {("POST", "locks"): "lock", ("PUT", "records"): "write"}.get((self.command, parts[0]))
                store.maybe_hold(self.headers.get("X-Worker") or request.get("by"), kind)
                with store.lock:
                    status, body = store.answer(self.command, parts, request, parse_qs(url.query), self.headers.get("X-Worker"))
                self.reply(status, body)

            do_GET = do_POST = do_PUT = do_DELETE = handle_any

            def log_message(self, *args):
                pass

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.server.daemon_threads = True
        self.server.handle_error = lambda *args: None
        self.url = f"http://127.0.0.1:{self.server.server_port}"
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    def maybe_hold(self, worker, kind):
        with self.lock:
            hold = self.holding == (worker, kind)
            if hold:
                self.holding, self.stalled = None, worker
        if hold:
            self.held.set()
            self.go.wait(30)

    def answer(self, method, parts, request, query, worker):
        what = parts[0]
        if what == "plans" and len(parts) == 1:
            if method == "GET":
                return 200, sorted(self.plans)
            return 200, {"plan": self.add(request["endpoints"])}
        if what == "plans":
            number = int(parts[1])
            if number not in self.plans:
                return 404, {"error": "no such plan"}
            if method == "DELETE":
                for name, record in self.records.items():
                    if record["plan"] == number:
                        self.wrong.append(f"plan {number} was deleted while the name {name} was using it")
                del self.plans[number]
                return 200, {}
            return 200, {"plan": number, "endpoints": self.plans[number]}
        if what == "records" and method == "GET":
            return 200, self.records if len(parts) == 1 else self.records[parts[1]]
        if what == "records":
            return self.write(parts[1], request)
        if what == "locks" and method == "POST":
            holder = self.locks.get(parts[1])
            # The lease of a stalled worker has run out, however long it asked for.
            if holder and holder[0] not in (request["by"], self.stalled) and holder[1] > time.monotonic():
                return 409, {"held_by": holder[0]}
            self.locks[parts[1]] = (request["by"], time.monotonic() + request["ttl_ms"] / 1000)
            return 200, {}
        if what == "locks":
            if self.locks.get(parts[1], ("",))[0] == query.get("by", [""])[0]:
                del self.locks[parts[1]]
            return 200, {}
        if what == "resolve":
            return 200, {"addresses": self.plans.get(self.records[parts[1]]["plan"], {}).get(parts[1], [])}
        return 404, {"error": "not found"}

    def write(self, name, request):
        record = self.records[name]
        if name in self.fail_writes:
            return 503, {"error": "try again later"}
        if "if_revision" in request and request["if_revision"] != record["revision"]:
            return 409, record
        old, new = record["plan"], request["plan"]
        if old in self.plans and new < old:
            self.wrong.append(f"the name {name} was moved from plan {old} back to plan {new}")
        if new not in self.plans:
            self.wrong.append(f"the name {name} was pointed at plan {new}, which does not exist")
        elif not self.plans[new].get(name):
            self.wrong.append(f"the name {name} was pointed at plan {new}, which has no address for it")
        self.records[name] = {"plan": new, "revision": record["revision"] + 1}
        return 200, self.records[name]

    def add(self, endpoints):
        self.number += 1
        self.plans[self.number] = endpoints
        return self.number

    def publish(self, empty=()):
        with self.lock:
            return self.add({name: [] if name in empty else [f"10.{n}.0.{self.number + 1}"]
                             for n, name in enumerate(NAMES, 1)})

    def at(self, plan, names=NAMES):
        return all(self.records[name]["plan"] == plan for name in names)


class Workers:
    def __init__(self, store):
        self.store, self.processes = store, []
        self.log = tempfile.NamedTemporaryFile(delete=False)

    def start(self, name):
        env = os.environ | {"STORE_URL": self.store.url, "WORKER": name, "POLL_MS": "50"}
        self.processes.append(subprocess.Popen(["/usr/local/bin/applier"], env=env, stdout=self.log, stderr=self.log))

    def stop(self):
        self.store.go.set()
        for process in self.processes:
            process.kill()
            process.wait()


def wait(condition, seconds):
    deadline = time.monotonic() + seconds
    while not condition():
        if time.monotonic() > deadline:
            return False
        time.sleep(0.02)
    return True


def nothing_wrong(store):
    if store.wrong:
        raise Fail(store.wrong[0] + ".")


def reaches(store, plan, seconds, message, names=NAMES):
    done = wait(lambda: store.at(plan, names) or bool(store.wrong), seconds)
    nothing_wrong(store)
    if not done:
        behind = ", ".join(f"{n} is on plan {store.records[n]['plan']}" for n in names if store.records[n]["plan"] != plan)
        raise Fail(f"{message} After {seconds} s, {behind}, not {plan}.")


# The four checks.


def stalled(workers_of):
    for kind in ("lock", "write"):
        store = Store()
        workers = workers_of(store)
        workers.start("a")
        store.publish()
        reaches(store, 1, 8, "A worker on its own did not apply the first plan.")
        store.holding = ("a", kind)
        store.publish()
        if not store.held.wait(3):
            if kind == "lock":
                continue  # The program takes no lease, so it cannot stall there.
            raise Fail("A worker did not write any record for a new plan.")
        workers.start("b")
        for plan in range(3, 7):
            store.publish()
            reaches(store, plan, 6, "While one worker was stalled, the other did not move the records on.")
        store.go.set()
        time.sleep(1.5)
        nothing_wrong(store)
        reaches(store, 6, 3, "After the stalled worker came back, the records were not left on the newest plan.")


def cleanup(workers_of):
    store = Store()
    workers = workers_of(store)
    workers.start("a")
    store.publish()
    reaches(store, 1, 8, "A worker on its own did not apply the first plan.")
    store.fail_writes = {"uploads"}  # The store refuses this one for a while.
    for plan in range(2, 9):
        store.publish()
        reaches(store, plan, 6, "While one name could not be written, the others were not moved on.", ["api", "api-v6"])
        time.sleep(0.2)
        nothing_wrong(store)
    store.fail_writes = set()
    store.publish()
    reaches(store, 9, 6, "Once writes worked again, not every name moved on.")
    wait(lambda: len(store.plans) <= 4, 3)
    nothing_wrong(store)
    if len(store.plans) > 4:
        raise Fail(f"Old plans that nothing uses are no longer cleaned away: {len(store.plans)} of 9 are still stored.")


def empty(workers_of):
    store = Store()
    workers = workers_of(store)
    workers.start("a")
    workers.start("b")
    store.publish()
    reaches(store, 1, 8, "The workers did not apply the first plan.")
    store.publish(empty=("api",))
    time.sleep(1.5)
    nothing_wrong(store)
    store.publish()
    reaches(store, 3, 6, "After a plan that was wrong for one name, a good plan was not applied.")


def repair(workers_of):
    store = Store()
    store.number = 6
    store.publish()
    store.publish()  # plans 7 and 8 exist, and every name points at plan 5, which does not
    store.records = {name: {"plan": 5, "revision": 12} for name in NAMES}
    workers = workers_of(store)
    workers.start("a")
    workers.start("b")
    reaches(store, 8, 6, "Started with names pointing at a plan that no longer exists, the workers did not put them right.")
    store.publish()
    reaches(store, 9, 6, "After the repair, a new plan was not applied.")


def run(check):
    """Exit 0 is a pass, 1 a fail, and 2 means the lab itself is broken."""
    started = []

    def workers_of(store):
        started.append(Workers(store))
        return started[-1]

    try:
        {"stalled": stalled, "cleanup": cleanup, "empty": empty, "repair": repair}[check](workers_of)
    except Fail as failure:
        print(str(failure)[0].upper() + str(failure)[1:])
        sys.exit(1)
    finally:
        for workers in started:
            workers.stop()


if __name__ == "__main__":
    run(sys.argv[1])
