python3 - <<'PY'
import threading
import time

from harness import Fail, friday, run, scan, sql, summary, together


def check():
    peak = 0
    done = threading.Event()

    def watch():
        nonlocal peak
        while not done.wait(0.05):
            [(now,)] = sql("SELECT count(*) FROM pg_stat_activity WHERE usename = 'gatepost'")
            peak = max(peak, now)

    watcher = threading.Thread(target=watch)
    watcher.start()
    started = time.monotonic()
    try:
        statuses = [status for status, _ in together(scan, friday(range(1, 201)), at_once=40)]
    finally:
        done.set()
        watcher.join()
    seconds = time.monotonic() - started

    problems = []
    failed = [status for status in statuses if status != 200]
    if failed:
        problems.append(f"{len(failed)} of 200 scans failed: {summary(failed)}.")
    if peak > 10:
        problems.append(f"The app held {peak} database connections at once. Its share of this database is 10.")
    if not failed and seconds > 5:
        problems.append(f"The rush took {seconds:.1f} s. It has to be over within 5 s.")
    if problems:
        raise Fail("\n".join(problems))


run(check)
PY
