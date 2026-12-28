"""Asks the counts service how many readers have a book on their shelf."""

import json
import logging
import os
import urllib.request

log = logging.getLogger("pages")

TIMEOUT = 1.0  # Seconds to wait for one answer.
ATTEMPTS = 10  # Try hard: a page without its count looks broken.


def readers(book: str) -> int | None:
    """The number of readers, or None when the counts service cannot say."""
    url = f"{os.environ['COUNTS_URL']}/count/{book}"
    for attempt in range(1, ATTEMPTS + 1):
        try:
            with urllib.request.urlopen(url, timeout=TIMEOUT) as response:
                return json.load(response)["readers"]
        except (OSError, ValueError) as error:
            log.warning("counts: call %d of %d for %s failed: %s", attempt, ATTEMPTS, book, error)
    return None
