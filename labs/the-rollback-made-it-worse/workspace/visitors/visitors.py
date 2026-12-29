"""Plays the people choosing seats."""

import time
import urllib.error
import urllib.request

answered, failed, since = 0, {}, time.monotonic()
while True:
    try:
        with urllib.request.urlopen("http://platform:8000/seats", timeout=3):
            answered += 1
    except urllib.error.HTTPError as error:
        failed[error.code] = failed.get(error.code, 0) + 1
    except OSError:
        failed["no answer"] = failed.get("no answer", 0) + 1
    if time.monotonic() - since >= 5:
        detail = "".join(f", {count} failed with {code}" for code, count in failed.items())
        print(f"last 5 s: {answered} answered{detail}", flush=True)
        answered, failed, since = 0, {}, time.monotonic()
    time.sleep(0.1)
