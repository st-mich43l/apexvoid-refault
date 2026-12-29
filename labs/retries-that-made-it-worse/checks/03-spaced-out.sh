python3 - <<'PY'
from statistics import median, quantiles

from harness import Fail, Pages, run


def check():
    pages = Pages("fail")
    try:
        for number in range(30):
            pages.view(f"book-{number}")
    finally:
        pages.stop()
    times = {}
    for book, moment in pages.counts.calls:
        times.setdefault(book, []).append(moment)
    second = [t[1] - t[0] for t in times.values() if len(t) > 1]
    third = [t[2] - t[1] for t in times.values() if len(t) > 2]

    if len(second) < 5:
        raise Fail("With every call failing, too few page views tried a second time to see how long they waited.")
    if median(second) < 0.05:
        raise Fail(
            f"After a failed call, the next one for that page came {median(second) * 1000:.0f} ms later. "
            "It should wait about 100 ms or more."
        )
    low, _, high = quantiles(second)
    if high - low < 0.015:
        raise Fail(
            f"Nearly every page view waited the same {median(second) * 1000:.0f} ms. "
            "Callers that fail together then come back together."
        )
    if len(third) >= 5 and median(third) - median(second) < 0.03:
        raise Fail(
            f"The wait before a third call ({median(third) * 1000:.0f} ms) is not longer than "
            f"before a second ({median(second) * 1000:.0f} ms)."
        )


run(check)
PY
