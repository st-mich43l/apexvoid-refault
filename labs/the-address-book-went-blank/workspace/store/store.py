"""The record store. It is not yours.

  GET    /plans              the numbers of the plans that exist
  POST   /plans              publish a plan: {"endpoints": {name: [address]}}
  GET    /plans/N            one plan, or 404
  DELETE /plans/N            remove a plan
  GET    /records            every name: {"plan": N, "revision": R, "by": who wrote it}
  PUT    /records/NAME       point a name at a plan: {"plan": N, "by": who}
                             With "if_revision": R, only if the record is still
                             at revision R; otherwise 409 and nothing changes.
  POST   /locks/NAME         take a lease: {"by": who, "ttl_ms": n}, or 409
  DELETE /locks/NAME?by=who  give it back
  GET    /resolve/NAME       the addresses a name has now
"""

import json
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

import network

plans, locks, numbers = {}, {}, [0]
records = {name: {"plan": 0, "revision": 0} for name in ("api", "api-v6", "uploads")}
lock = threading.Lock()


def log(text):
    now = time.time()
    print(f"{time.strftime('%H:%M:%S', time.gmtime(now))}.{int(now * 1000) % 1000:03} {text}", flush=True)


class Handler(BaseHTTPRequestHandler):
    def reply(self, status, body=None):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def body(self):
        return json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))) or b"{}")

    def do_GET(self):
        parts = urlparse(self.path).path.strip("/").split("/")
        with lock:
            if parts == ["plans"]:
                return self.reply(200, sorted(plans))
            if len(parts) == 2 and parts[0] == "plans":
                number = int(parts[1])
                if number not in plans:
                    return self.reply(404, {"error": "no such plan"})
                return self.reply(200, {"plan": number, "endpoints": plans[number]})
            if parts == ["records"]:
                return self.reply(200, records)
            if len(parts) == 2 and parts[0] == "resolve" and parts[1] in records:
                return self.reply(200, {"addresses": plans.get(records[parts[1]]["plan"], {}).get(parts[1], [])})
        self.reply(404, {"error": "not found"})

    def do_POST(self):
        parts = urlparse(self.path).path.strip("/").split("/")
        request = self.body()
        with lock:
            if parts == ["plans"]:
                numbers[0] += 1
                plans[numbers[0]] = request["endpoints"]
                return self.reply(200, {"plan": numbers[0]})
            if len(parts) == 2 and parts[0] == "locks":
                holder = locks.get(parts[1])
                if holder and holder[0] != request["by"] and holder[1] > time.monotonic():
                    return self.reply(409, {"held_by": holder[0]})
                locks[parts[1]] = (request["by"], time.monotonic() + request["ttl_ms"] / 1000)
                return self.reply(200, {})
        self.reply(404, {"error": "not found"})

    def do_DELETE(self):
        url = urlparse(self.path)
        parts = url.path.strip("/").split("/")
        if len(parts) == 2 and parts[0] == "plans":
            number = int(parts[1])
            network.deleting(number)
            with lock:
                plans.pop(number, None)
            log(f"plan {number} deleted by {self.headers.get('X-Worker')}")
            return self.reply(200, {})
        if len(parts) == 2 and parts[0] == "locks":
            with lock:
                if locks.get(parts[1], ("",))[0] == parse_qs(url.query).get("by", [""])[0]:
                    del locks[parts[1]]
            return self.reply(200, {})
        self.reply(404, {"error": "not found"})

    def do_PUT(self):
        name = urlparse(self.path).path.strip("/").split("/")[-1]
        request = self.body()
        started = time.monotonic()
        delayed = network.arriving(name, request)
        with lock:
            record = records[name]
            if "if_revision" in request and request["if_revision"] != record["revision"]:
                status, answer = 409, record
            else:
                status = 200
                records[name] = answer = {"plan": request["plan"], "revision": record["revision"] + 1, "by": request["by"]}
        took = time.monotonic() - started
        outcome = "now follows" if status == 200 else "was NOT changed to"
        log(f"{name} {outcome} plan {request['plan']}, asked by {request['by']}" + (f" (the request took {took:.1f} s)" if took > 1 else ""))
        if delayed:
            network.arrived()
        self.reply(status, answer)

    def log_message(self, *args):
        pass


if __name__ == "__main__":
    log("store ready")
    ThreadingHTTPServer(("0.0.0.0", 8500), Handler).serve_forever()
