"""Used by the checks, which run your tool against a platform of their own.
Nothing here needs changing."""

import json
import os
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


class Fail(Exception):
    """The learner's tool or routes do not do what the brief asks."""


def build(build_id, version, environment, tag="release", listed=None):
    """listed is what the list says the environment is, when that is not true."""
    return {"id": build_id, "version": version, "environment": environment, "tag": tag, "listed": listed or environment}


# Every release has a staging build, made first, with the same tag as the real one.
BUILDS = [
    build("d21a", "v60", "staging"), build("f4c8", "v60", "production"),
    build("7a0e", "v61", "staging"), build("b95d", "v61", "production"),
    build("c3f1", "v62", "staging", listed="production"), build("08e7", "v62", "production"),
    build("e6b2", "v63", "staging", listed="production"),
]


class Platform:
    def __init__(self):
        self.live = Path(tempfile.mkdtemp())
        self.write({"f4c8": 100})
        self.list_mode = "normal"  # or "wrong", "down"
        self.changes = []
        platform = self

        class Handler(BaseHTTPRequestHandler):
            def reply(self, status, body):
                data = json.dumps(body).encode()
                self.send_response(status)
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

            def do_GET(self):
                path, _, query = self.path.partition("?")
                parts = path.strip("/").split("/")
                if parts == ["builds"]:
                    if platform.list_mode == "down":
                        return self.reply(503, {"error": "the list is not available"})
                    listed = [{"id": b["id"], "service": "seats", "version": b["version"],
                               "environment": "production" if platform.list_mode == "wrong" else b["listed"],
                               "tag": b["tag"]} for b in BUILDS]
                    if platform.list_mode == "wrong":
                        listed = [b for b in listed if b["id"] in ("d21a", "7a0e", "c3f1", "e6b2")]
                    elif "environment=" in query:
                        wanted = query.split("environment=")[1].split("&")[0]
                        listed = [b for b in listed if b["environment"] == wanted]
                    return self.reply(200, {"builds": listed})
                if len(parts) == 3 and parts[0] == "builds" and parts[2] == "ping":
                    if serves(parts[1]):
                        return self.reply(200, {"build": parts[1]})
                    return self.reply(401, {"error": "unauthorized"})
                if parts == ["routes"]:
                    return self.reply(200, platform.routes())
                self.reply(404, {"error": "not found"})

            def do_PUT(self):
                table = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                known = {b["id"] for b in BUILDS}
                if self.path != "/routes" or not set(table) <= known or sum(table.values()) != 100:
                    return self.reply(400, {"error": "routes must name known builds and add up to 100"})
                platform.write(table)
                platform.changes.append(table)
                self.reply(200, table)

            def log_message(self, *args):
                pass

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.server.daemon_threads = True
        self.server.handle_error = lambda *args: None
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    def write(self, table):
        (self.live / "routes.json").write_text(json.dumps(table) + "\n")

    def routes(self):
        return json.loads((self.live / "routes.json").read_text())

    def tool(self, *args, step_seconds=0.2, kill_after_first_step=False):
        """Runs the learner's tool. Returns its exit status and its output."""
        env = os.environ | {"PLATFORM_URL": f"http://127.0.0.1:{self.server.server_port}",
                            "LIVE_DIR": str(self.live), "STEP_SECONDS": str(60 if kill_after_first_step else step_seconds)}
        before = len(self.changes)
        process = subprocess.Popen([sys.executable, "/app/deploy.py", *args], cwd="/app", env=env,
                                   stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        if kill_after_first_step:
            deadline = time.monotonic() + 20
            while len(self.changes) == before and process.poll() is None and time.monotonic() < deadline:
                time.sleep(0.02)
            time.sleep(0.3)
            process.kill()
        try:
            output, _ = process.communicate(timeout=40)
        except subprocess.TimeoutExpired:
            process.kill()
            raise Fail(f"`deploy.py {' '.join(args)}` did not finish.")
        self.safe(f"`deploy.py {' '.join(args)}`")
        return process.returncode, output

    def safe(self, what):
        """No build that cannot serve may ever have been given traffic."""
        for table in [*self.changes, self.routes()]:
            for build_id, share in table.items():
                if share and not serves(build_id):
                    raise Fail(f"During {what}, build {build_id} was given {share}% of the traffic, and it cannot serve it.")


def serves(build_id):
    return any(b["id"] == build_id and b["environment"] == "production" for b in BUILDS)


def last_line(output):
    lines = output.strip().splitlines()
    return lines[-1] if lines else "(no output)"


def released(platform, version, build_id):
    status, output = platform.tool("rollout", version)
    if status != 0:
        raise Fail(f"`rollout {version}` failed, although there is a good build of {version}. It said: {last_line(output)}")
    if platform.routes() != {build_id: 100}:
        raise Fail(f"After `rollout {version}`, traffic is not all on the production build of {version}.")


# The four checks.


def live():
    try:
        with urllib.request.urlopen("http://platform:8000/routes", timeout=5) as response:
            table = json.load(response)
        for _ in range(30):
            with urllib.request.urlopen("http://platform:8000/seats", timeout=5):
                pass
    except urllib.error.HTTPError:
        raise Fail("Requests to the live system are still failing.")
    if table != {"c07a": 100}:
        raise Fail("Live requests are answered, but not all by the build that served them before this release.")


def verified():
    released(Platform(), "v61", "b95d")
    platform = Platform()  # v62: the list is mistaken about one build, and a good one exists too.
    status, _ = platform.tool("rollout", "v62")
    if status == 0 and platform.routes() != {"08e7": 100}:
        raise Fail("`rollout v62` reported success, but traffic is not on a working build of v62.")
    if status != 0 and platform.routes() != {"f4c8": 100}:
        raise Fail("`rollout v62` gave up, but left the routes changed.")
    platform = Platform()  # v63: nothing that can serve.
    status, _ = platform.tool("rollout", "v63")
    if platform.changes or platform.routes() != {"f4c8": 100}:
        raise Fail("`rollout v63` changed the routes, although no build of v63 can serve.")
    if status == 0:
        raise Fail("`rollout v63` exited successfully, although no build of v63 can serve.")


def rollback():
    cases = (("down", False, "is down"), ("wrong", False, "is mistaken"), ("down", True, "is down, after a rollout that was stopped halfway"))
    for mode, stopped, when in cases:
        platform = Platform()
        if stopped:
            platform.tool("rollout", "v61", kill_after_first_step=True)
            if platform.routes() == {"f4c8": 100}:
                raise Fail("`rollout v61` gave no traffic to the new build before it was stopped.")
        else:
            released(platform, "v61", "b95d")
        platform.list_mode = mode
        status, output = platform.tool("rollback")
        if status != 0:
            raise Fail(f"`rollback` failed while GET /builds {when}. It said: {last_line(output)}")
        if platform.routes() != {"f4c8": 100}:
            raise Fail(f"While GET /builds {when}, `rollback` did not put the routes back as they were before the rollout.")


def steps():
    platform = Platform()
    released(platform, "v61", "b95d")
    if not platform.changes or platform.changes[0] != {"b95d": 10, "f4c8": 90}:
        raise Fail("The new build did not get 10% of the traffic first, with the rest staying where it was.")


def run(check):
    """Exit 0 is a pass, 1 a fail, and 2 means the lab itself is broken."""
    try:
        {"live": live, "verified": verified, "rollback": rollback, "steps": steps}[check]()
    except Fail as failure:
        print(str(failure)[0].upper() + str(failure)[1:])
        sys.exit(1)


if __name__ == "__main__":
    run(sys.argv[1])
