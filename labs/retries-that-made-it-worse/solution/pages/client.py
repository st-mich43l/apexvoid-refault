"""Asks the counts service how many readers have a book on their shelf."""

import json
import logging
import os
import random
import time
import urllib.request

log = logging.getLogger("pages")

TIMEOUT = 0.4  # Seconds to wait for one answer. A healthy one takes a fraction of that.
ATTEMPTS = 3  # A page is better without its count than late, and counts better off.
BACKOFF = 0.2  # The longest wait before the second call. It doubles after that.


def readers(book: str) -> int | None:
    """The number of readers, or None when the counts service cannot say."""
    url = f"{os.environ['COUNTS_URL']}/count/{book}"
    for attempt in range(1, ATTEMPTS + 1):
        if attempt > 1:
            # Longer each time, so a struggling service gets room, and random, so
            # that views that failed together do not call again together.
            time.sleep(random.uniform(0.5, 1.0) * BACKOFF * 2 ** (attempt - 2))
        try:
            with urllib.request.urlopen(url, timeout=TIMEOUT) as response:
                return json.load(response)["readers"]
        except (OSError, ValueError) as error:
            log.warning("counts: call %d of %d for %s failed: %s", attempt, ATTEMPTS, book, error)
    return None
