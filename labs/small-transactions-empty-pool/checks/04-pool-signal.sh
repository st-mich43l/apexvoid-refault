python3 - <<'PY'
import time
from concurrent.futures import ThreadPoolExecutor

import psycopg

from harness import ADMIN_DSN, Fail, call, friday, name, run, scan


def signal():
    return call("GET", "/health/pool", timeout=3)[0]


def becomes(status, seconds):
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        if signal() == status:
            return True
        time.sleep(0.1)
    return False


def check():
    status = signal()
    if status != 200:
        raise Fail(f"GET /health/pool should answer 200 while the service is idle, got {name(status)}.")

    # Hold the tables, so that every request that reaches the database stays there.
    reported = False
    with ThreadPoolExecutor(30) as doors, psycopg.connect(ADMIN_DSN) as lock:
        lock.execute("LOCK TABLE tickets, wallet_passes IN ACCESS EXCLUSIVE MODE")
        try:
            scans = []
            deadline = time.monotonic() + 6
            while not reported and time.monotonic() < deadline:
                if all(s.done() for s in scans):
                    scans = [doors.submit(scan, code) for code in friday(range(1, 31))]
                time.sleep(0.1)
                reported = signal() == 503
        finally:
            lock.rollback()  # Before leaving, or the waiting requests never finish.

    if not reported:
        raise Fail("Every database connection was stuck in use, and GET /health/pool never answered 503.")
    if not becomes(200, 10):
        raise Fail("GET /health/pool stayed unhealthy after the connections were free again.")


run(check)
PY
