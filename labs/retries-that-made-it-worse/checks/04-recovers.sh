python3 - <<'PY'
import threading
import time

from harness import Fail, Pages, run

PER_SECOND = 8


def check():
    pages = Pages("queue")
    views = []  # [started, had a count]
    stop = threading.Event()

    def one(record):
        try:
            record[1] = pages.view("salt-and-iron")[0] is not None
        except Fail:
            pass

    def load():
        due = time.monotonic()
        while not stop.is_set():
            record = [time.monotonic(), False]
            views.append(record)
            threading.Thread(target=one, args=(record,), daemon=True).start()
            due += 1 / PER_SECOND
            time.sleep(max(0, due - time.monotonic()))

    def window():
        """Views started between 7 and 2 seconds ago, and how many had a count."""
        now = time.monotonic()
        recent = [had for started, had in list(views) if now - 7 < started <= now - 2]
        return sum(recent), len(recent)

    try:
        threading.Thread(target=load, daemon=True).start()
        time.sleep(8)
        had, total = window()
        if had < total * 0.9:
            raise Fail(f"Before anything went wrong, only {had} of {total} page views had a count.")
        pages.counts.stall(8)
        time.sleep(8)
        deadline = time.monotonic() + 40
        while True:
            time.sleep(1)
            had, total = window()
            if time.monotonic() > deadline - 30 and total and had >= total * 0.9:
                return
            if time.monotonic() > deadline:
                received = sum(1 for _, moment in list(pages.counts.calls) if moment > time.monotonic() - 5) / 5
                raise Fail(
                    "Counts stalled for 8 s. It has now been answering again for 40 s, and the pages have not\n"
                    f"recovered: {had} of the last {total} page views had a count, and counts is receiving "
                    f"{received:.0f} calls a second."
                )
    finally:
        stop.set()
        pages.stop()


run(check)
PY
