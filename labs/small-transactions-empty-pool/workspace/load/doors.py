"""Plays the venue doors: a wave of Saturday's tickets every few seconds."""

import time
from collections import Counter

from harness import BUSY, PAUSE, call, scan, sql, together

WAVE = 30


def unused_tickets():
    query = "SELECT code FROM tickets WHERE event_id = 2 AND used_at IS NULL ORDER BY code LIMIT %s"
    rows = sql(query, (WAVE,))
    if len(rows) < WAVE:  # Saturday sold out: start the evening again.
        sql("UPDATE tickets SET used_at = NULL WHERE event_id = 2")
        rows = sql(query, (WAVE,))
    return [code for (code,) in rows]


def wave():
    started = time.monotonic()
    results = together(scan, unused_tickets(), at_once=WAVE)
    turned_away = Counter(status for status, _ in results if status != 200)
    detail = ", ".join(f"{count}x HTTP {status}" for status, count in sorted(turned_away.items()))
    print(
        f"{time.strftime('%H:%M:%S')} doors: {len(results)} scans, "
        f"{len(results) - turned_away.total()} admitted, {turned_away.total()} turned away"
        f"{f' ({detail})' if detail else ''}, {time.monotonic() - started:.1f} s"
    )


def paused():
    # A check pauses the doors. The limit is in case one is killed part way.
    return PAUSE.exists() and time.time() - PAUSE.stat().st_mtime < 300


def main():
    while call("GET", "/health", timeout=2)[0] != 200:  # The app is still starting.
        time.sleep(1)
    while True:
        BUSY.touch()  # Before looking at PAUSE, so a check never misses a wave.
        try:
            if not paused():
                wave()
        except Exception as error:
            print(f"doors: {error}")
        finally:
            BUSY.unlink(missing_ok=True)
        time.sleep(3)


if __name__ == "__main__":
    main()
