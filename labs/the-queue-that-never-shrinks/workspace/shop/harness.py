"""Runs your sender against its own topic and its own mail service."""

import json
import os
import socket
import subprocess
import sys
import threading
import time
import uuid

from confluent_kafka import Consumer, Producer, TopicPartition
from confluent_kafka.admin import AdminClient, NewTopic

from mail import Mail

BOOTSTRAP = "kafka:9092"
PARTITIONS = 3


class StoppingMail(Mail):
    """A mail service that holds a chosen request until its sender is gone.

    stops lists (orders, moment): once that many orders are confirmed, the next
    request is held either before the confirmation goes out or after it, and
    before the sender is answered.
    """

    def __init__(self, delay_ms, stops):
        super().__init__(0, delay_ms)
        self.stops = list(stops)
        self.holding = {}  # request thread -> moment
        self.held = threading.Event()

    def before_sending(self, request):
        with self.lock:
            if self.stops and len(self.sent) >= self.stops[0][0]:
                self.holding[threading.get_ident()] = self.stops.pop(0)[1]
        return self.hold("before", request)

    def after_sending(self, request):
        return self.hold("after", request)

    def hold(self, moment, request):
        if self.holding.get(threading.get_ident()) != moment:
            return False
        del self.holding[threading.get_ident()]
        self.held.set()
        until = time.monotonic() + 30
        while time.monotonic() < until:
            try:
                if request.connection.recv(1, socket.MSG_PEEK | socket.MSG_DONTWAIT) == b"":
                    break
            except BlockingIOError:
                pass
            except OSError:
                break
            time.sleep(0.05)
        return True


class Trial:
    def __init__(self, orders, delay_ms, stops=()):
        self.name = "check-" + uuid.uuid4().hex[:8]
        self.orders = orders
        admin = AdminClient({"bootstrap.servers": BOOTSTRAP})
        admin.create_topics([NewTopic(self.name, PARTITIONS, 1)])[self.name].result(30)
        producer = Producer({"bootstrap.servers": BOOTSTRAP})
        for n in range(orders):
            order = {"order": f"C-{n}", "to": "check@example.com"}
            producer.produce(self.name, key=order["order"], value=json.dumps(order))
        producer.flush(30)
        self.mail = StoppingMail(delay_ms, stops)
        threading.Thread(target=self.mail.serve_forever, daemon=True).start()
        self.reader = Consumer({"bootstrap.servers": BOOTSTRAP, "group.id": self.name})
        self.senders = []
        self.log = open(f"/tmp/{self.name}.log", "w+")

    def start(self):
        env = dict(
            os.environ,
            TOPIC=self.name,
            GROUP=self.name,
            MAIL_URL=f"http://127.0.0.1:{self.mail.server_address[1]}",
        )
        sender = subprocess.Popen(
            ["python", "/app/sender/sender.py"], env=env, stdout=self.log, stderr=subprocess.STDOUT
        )
        self.senders.append(sender)
        return sender

    def recorded(self):
        """How many orders the group has recorded as done."""
        parts = [TopicPartition(self.name, p) for p in range(PARTITIONS)]
        return sum(max(p.offset, 0) for p in self.reader.committed(parts, timeout=10))

    def running(self):
        for sender in self.senders:
            if sender.poll() is not None and sender.returncode > 0:
                self.log.seek(0)
                print("sender.py stopped:\n" + "".join(self.log.readlines()[-6:]).rstrip())
                self.finish(1)

    def wait(self, done, seconds):
        deadline = time.monotonic() + seconds
        while time.monotonic() < deadline:
            self.running()
            if done():
                return True
            time.sleep(0.2)
        return False

    def all_once(self):
        s = self.mail.stats()
        return s["orders"] == self.orders and s["more_than_once"] == 0 and self.recorded() == self.orders

    def summary(self):
        s = self.mail.stats()
        return (
            f"{s['orders']} of {self.orders} orders confirmed, {s['more_than_once']} of them more than once; "
            f"{self.recorded()} recorded as done."
        )

    def finish(self, code, message=""):
        for sender in self.senders:
            sender.kill()
        if message:
            print(message)
        sys.stdout.flush()
        os._exit(code)


def once():
    trial = Trial(400, 50)
    trial.start()
    if not trial.wait(trial.all_once, 60):
        trial.finish(1, "After a minute: " + trial.summary())
    time.sleep(12)  # Long enough for anything to come round again.
    trial.finish(0 if trial.all_once() else 1, "" if trial.all_once() else "A little later: " + trial.summary())


def steady():
    trial = Trial(600, 200)
    trial.start()
    if not trial.wait(lambda: trial.mail.stats()["orders"] > 0, 30):
        trial.finish(1, "Nothing was sent in 30 seconds.")
    last, when, started = 0, time.monotonic(), time.monotonic()
    while time.monotonic() - started < 45:
        trial.running()
        now = trial.recorded()
        if now > last:
            last, when = now, time.monotonic()
        if time.monotonic() - when > 15:
            trial.finish(1, f"On a slow mail day nothing new was recorded as done for 15 seconds. {trial.summary()}")
        time.sleep(0.5)
    if trial.mail.stats()["more_than_once"]:
        trial.finish(1, "On a slow mail day: " + trial.summary())
    trial.finish(0)


def killed():
    # Killed once before a confirmation goes out, and once just after one has.
    trial = Trial(150, 100, stops=[(40, "before"), (90, "after")])
    sender = trial.start()
    for _ in range(2):
        if not trial.wait(trial.mail.held.is_set, 60):
            trial.finish(1, "Before the sender could be stopped: " + trial.summary())
        sender.kill()
        sender.wait()
        trial.mail.held.clear()
        time.sleep(1)
        sender = trial.start()
    if not trial.wait(trial.all_once, 75):
        trial.finish(1, "After the sender was killed and started again: " + trial.summary())
    trial.finish(0)


def joined():
    trial = Trial(400, 50)
    trial.start()
    if not trial.wait(lambda: trial.mail.stats()["orders"] >= 50, 45):
        trial.finish(1, "Before the second sender started: " + trial.summary())
    trial.start()
    if not trial.wait(trial.all_once, 75):
        trial.finish(1, "With a second sender started part of the way: " + trial.summary())
    time.sleep(8)
    trial.finish(0 if trial.all_once() else 1, "" if trial.all_once() else "A little later: " + trial.summary())


{"once": once, "steady": steady, "killed": killed, "joined": joined}[sys.argv[1]]()
