"""Plays the people looking up fares."""

import threading
import time
import urllib.error
import urllib.request

counts = {"ok": 0, "failed": 0}
failed = {}
lock = threading.Lock()


def look_up(route):
    try:
        with urllib.request.urlopen(f"http://lookup:8000/fare/{route}", timeout=5):
            outcome = "ok"
    except (urllib.error.URLError, OSError):
        outcome = "failed"
    with lock:
        counts[outcome] += 1
        if outcome == "failed":
            failed[route] = failed.get(route, 0) + 1


def report():
    while True:
        time.sleep(5)
        with lock:
            routes = ", ".join(f"{route} {n}" for route, n in sorted(failed.items()))
            print(f"last 5 s: {counts['ok']} lookups answered, {counts['failed']} failed" + (f" ({routes})" if routes else ""), flush=True)
            counts.update(ok=0, failed=0)
            failed.clear()


threading.Thread(target=report, daemon=True).start()
tick = 0
while True:
    tick += 1
    routes = ["north-isles", "north-sound"]
    threading.Thread(target=look_up, args=(routes[tick % 2],), daemon=True).start()
    if tick % 8 == 0:
        threading.Thread(target=look_up, args=(["south-quay", "south-point"][tick // 8 % 2],), daemon=True).start()
    time.sleep(0.05)
