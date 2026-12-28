"""Plays the visitors: eight page views a second, whatever happens."""

import json
import threading
import time
import urllib.request

BOOKS = ["north-of-the-river", "a-quiet-harbour", "salt-and-iron", "the-long-field", "paper-lanterns"]
PER_SECOND = 8

lock = threading.Lock()
views = {"with": 0, "without": 0, "failed": 0, "seconds": 0.0}


def view(book):
    started = time.monotonic()
    try:
        with urllib.request.urlopen(f"http://pages:8000/books/{book}", timeout=30) as response:
            outcome = "without" if json.load(response)["readers"] is None else "with"
    except OSError:
        outcome = "failed"
    with lock:
        views[outcome] += 1
        views["seconds"] += time.monotonic() - started


def report():
    with lock:
        done = views["with"] + views["without"] + views["failed"]
        if done:
            print(
                f"{time.strftime('%H:%M:%S')} visitors: {done} pages in 5 s, {views['with']} with a count, "
                f"{views['without']} without, {views['failed']} failed, {views['seconds'] / done:.1f} s on average"
            )
        views.update({"with": 0, "without": 0, "failed": 0, "seconds": 0.0})


number = 0
next_view = next_report = time.monotonic()
next_report += 5
while True:
    threading.Thread(target=view, args=(BOOKS[number % len(BOOKS)],), daemon=True).start()
    number += 1
    next_view += 1 / PER_SECOND
    time.sleep(max(0, next_view - time.monotonic()))
    if time.monotonic() >= next_report:
        next_report += 5
        report()
