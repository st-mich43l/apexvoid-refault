"""Used by the checks, which start a second, private copy of your app with a queue
of their own. Nothing here needs changing."""

import json
import os
import shutil
import socket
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
    """The learner's app does not do what the brief asks."""


class Queue:
    """Behaves like the shop's queue, with a lease of half a second."""

    LEASE, RETRY = 0.5, 0.2

    def __init__(self):
        self.queues, self.lock, self.deliveries = {}, threading.Lock(), {}
        self.before_delivery = lambda key, attempt: None
        queue = self

        class Handler(BaseHTTPRequestHandler):
            def reply(self, body):
                data = json.dumps(body).encode()
                self.send_response(200)
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

            def do_GET(self):
                self.reply({"messages": queue.list(self.path.strip("/").split("/")[-1])})

            def do_POST(self):
                _, name, action = self.path.strip("/").split("/")
                request = json.loads(self.rfile.read(int(self.headers["Content-Length"])) or b"{}")
                self.reply({"messages": queue.act(name, action, request)})

            def log_message(self, *args):
                pass

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.server.handle_error = lambda *args: None
        self.url = f"http://127.0.0.1:{self.server.server_port}"
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    def publish(self, key, body, name="orders"):
        self.act(name, "publish", {"id": key, "body": body})

    def list(self, name):
        with self.lock:
            now = time.monotonic()
            return [{"id": key, "attempts": m["attempts"], "in_flight": m["visible"] > now, "body": m["body"]}
                    for key, m in self.queues.get(name, {}).items()]

    def act(self, name, action, request):
        delivered = []
        with self.lock:
            queue = self.queues.setdefault(name, {})
            now = time.monotonic()
            if action == "publish":
                queue[request["id"]] = {"body": request["body"], "attempts": 0, "visible": now}
            elif action == "pull":
                for key, message in queue.items():
                    if message["visible"] <= now and len(delivered) < request.get("max", 10):
                        message["attempts"] += 1
                        message["visible"] = now + self.LEASE
                        self.deliveries[key] = message["attempts"]
                        self.before_delivery(key, message["attempts"])
                        delivered.append({"id": key, "attempts": message["attempts"], "body": message["body"]})
            elif action == "ack":
                queue.pop(request["id"], None)
            elif action == "nack" and request["id"] in queue:
                queue[request["id"]]["visible"] = now + self.RETRY
        return delivered


class App:
    def __init__(self):
        self.queue = Queue()
        self.data = Path(tempfile.mkdtemp())
        self.output = self.data / "app.log"
        with socket.socket() as probe:
            probe.bind(("127.0.0.1", 0))
            self.port = probe.getsockname()[1]
        self.process = None

    def start(self):
        env = os.environ | {"LISTEN": f"127.0.0.1:{self.port}", "QUEUE_URL": self.queue.url, "DATA_DIR": str(self.data)}
        with self.output.open("a") as out:
            self.process = subprocess.Popen(["/usr/local/bin/app"], env=env, stdout=out, stderr=out)
        if not wait(lambda: not self.alive() or self.get("/health")[0] == 200, 30) or not self.alive():
            raise Fail("The app did not start and answer GET /health.")
        return self

    def stop(self):
        if self.process:
            self.process.kill()
            self.process.wait()

    def alive(self):
        return self.process.poll() is None

    def log(self):
        return self.output.read_text(errors="replace")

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

    def must_be_up(self):
        if not self.alive():
            raise Fail("The app exited while it was handling messages, and the whole shop went down with it.")
        if self.get("/menu")[0] != 200:
            raise Fail("GET /menu stopped answering while messages were being handled.")

    def set_aside(self):
        return {message["id"]: message for message in self.queue.list("orders.failed")}

    def wait_until_moved(self, keys, seconds=12):
        """Waits until each message is in orders.failed and gone from orders. Stops early if the app dies."""
        def moved():
            waiting = {message["id"] for message in self.queue.list("orders")}
            return not self.alive() or (set(keys) <= set(self.set_aside()) and not set(keys) & waiting)

        wait(moved, seconds)


def wait(condition, seconds):
    deadline = time.monotonic() + seconds
    while not condition():
        if time.monotonic() > deadline:
            return False
        time.sleep(0.05)
    return True


PRICES = {"miso-ramen": (950, "Miso ramen"), "lemon-risotto": (875, "Lemon risotto"),
          "black-bean-tacos": (790, "Black bean tacos"), "green-curry": (910, "Green curry")}


def good_order(number):
    dishes = list(PRICES)
    items = [{"sku": dishes[number % 4], "qty": number % 3 + 1}, {"sku": dishes[(number + 1) % 4], "qty": 1}]
    address = {"street": f"{number} Quay Street", "city": "Faro"}
    return {"order": f"check-{number}", "customer": f"Customer {number}", "items": items,
            "delivery": {"type": "home", "address": address}}


def receipt(order):
    address = order["delivery"]["address"]
    return {
        "order": order["order"],
        "pence": sum(PRICES[i["sku"]][0] * i["qty"] for i in order["items"]),
        "lines": ", ".join(f"{i['qty']} x {PRICES[i['sku']][1]}" for i in order["items"]),
        "box": PRICES[order["items"][0]["sku"]][1],
        "label": f"{order['customer']}, {address['street']}, {address['city']}",
    }


def bad_orders():
    """Orders the shop should never have sent, each wrong in its own way."""
    base = good_order(90)
    return {
        "check-no-address": base | {"order": "check-no-address", "delivery": {"type": "collect"}},
        "check-no-items": base | {"order": "check-no-items", "items": []},
        "check-off-menu": base | {"order": "check-off-menu", "items": [{"sku": "soup-of-the-day", "qty": 1}]},
    }


def receipts_right(app, orders):
    return all(app.get(f"/orders/{o['order']}") == (200, receipt(o)) for o in orders)


# The four checks.


def stays_up(app):
    for key, body in bad_orders().items():
        app.queue.publish(key, body)
    wait(lambda: not app.alive(), 4)
    app.must_be_up()


def good_as_before(app):
    orders = [good_order(n) for n in range(1, 13)]
    flaky = good_order(40)
    # Saving this one receipt fails on its first two deliveries: something is in the way.
    blocker = app.data / "receipts" / f"{flaky['order']}.json"
    blocker.mkdir()

    def clear(key, attempt):
        if key == flaky["order"] and attempt == 3:
            shutil.rmtree(blocker)

    app.queue.before_delivery = clear
    app.queue.publish("check-no-address", bad_orders()["check-no-address"])
    for order in [*orders, flaky]:
        app.queue.publish(order["order"], order)
    done = wait(lambda: not app.alive() or receipts_right(app, orders), 12)
    app.must_be_up()
    if not done or not receipts_right(app, orders):
        raise Fail("Good orders did not all get the same receipt as before while another message kept failing.")
    if not wait(lambda: receipts_right(app, [flaky]), 8):
        raise Fail("Saving one order's receipt failed twice and would then have worked, but the order never got its receipt. "
                   "A message needs at least three tries.")
    if flaky["order"] in app.set_aside():
        raise Fail("An order that only failed twice was set aside as well as handled.")


def set_aside(app):
    bad = {"check-no-address": bad_orders()["check-no-address"], "check-off-menu": bad_orders()["check-off-menu"],
           "check-unreadable": "this is not an order"}
    good = [good_order(n) for n in range(20, 25)]
    for key, body in bad.items():
        app.queue.publish(key, body)
    for order in good:
        app.queue.publish(order["order"], order)
    app.wait_until_moved(bad)
    app.must_be_up()
    moved = app.set_aside()
    waiting = {m["id"] for m in app.queue.list("orders")}
    for key, body in bad.items():
        if key not in moved and key not in waiting:
            raise Fail(f"The message {key} is in neither orders nor orders.failed. It disappeared without a trace.")
        if key not in moved or key in waiting:
            raise Fail(f"The message {key} is still in orders (deliveries so far: {app.queue.deliveries.get(key, 0)}). "
                       "A message that keeps failing has to move to orders.failed.")
        if moved[key]["body"] != body:
            raise Fail(f"The message {key} reached orders.failed, but not with the body it arrived with.")
        if app.queue.deliveries[key] > 5:
            raise Fail(f"The message {key} was delivered {app.queue.deliveries[key]} times before it was set aside. Five is the most.")
    if not wait(lambda: receipts_right(app, good), 5):
        raise Fail("Good orders lost their receipts while bad ones were in the queue.")


def visible(app):
    status, body = app.get("/health/messages")
    if (status, body) != (200, {"set_aside": 0}):
        raise Fail(f'With nothing set aside, GET /health/messages should answer 200 {{"set_aside": 0}}. It answered {status}.')
    bad = {key: bad_orders()[key] for key in ("check-no-address", "check-off-menu")}
    for key, message in bad.items():
        app.queue.publish(key, message)
    app.wait_until_moved(bad)
    app.must_be_up()

    def named(key):
        return any(key in line and "orders.failed" in line for line in app.log().splitlines())

    wait(lambda: all(named(key) for key in bad), 2)
    for when in ("", "After a restart of the app, "):
        if when:
            app.stop()
            app.start()
        status, body = app.get("/health/messages")
        if (status, body) != (503, {"set_aside": 2}):
            raise Fail(f'{when}with 2 messages set aside, GET /health/messages should answer 503 {{"set_aside": 2}}. '
                       f"It answered {status} {body}.")
    for key in bad:
        if not named(key):
            raise Fail(f"No line of the log names {key} together with orders.failed.")


def run(check):
    """Exit 0 is a pass, 1 a fail, and 2 means the lab itself is broken."""
    app = App()
    try:
        app.start()
        {"stays-up": stays_up, "good-as-before": good_as_before, "set-aside": set_aside, "visible": visible}[check](app)
    except Fail as failure:
        print(str(failure)[0].upper() + str(failure)[1:])
        sys.exit(1)
    finally:
        app.stop()


if __name__ == "__main__":
    run(sys.argv[1])
