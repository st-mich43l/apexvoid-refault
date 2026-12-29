python3 - <<'PY'
from harness import Fail, Pages, READERS, run


def check():
    pages = Pages("ok")
    try:
        pages.view("salt-and-iron")
        if len(pages.counts.calls) != 1:
            raise Fail(f"With counts healthy, one page view should call it once, not {len(pages.counts.calls)} times.")
    finally:
        pages.stop()

    pages = Pages("fail-once")
    try:
        if pages.view("salt-and-iron")[0] != READERS:
            raise Fail("One call to counts failed, and the page lost its count.")
    finally:
        pages.stop()

    pages = Pages("fail")
    try:
        readers, _ = pages.view("salt-and-iron")
        calls = len(pages.counts.calls)
        if calls > 3:
            raise Fail(f"With counts failing, one page view called it {calls} times. It may cost counts 3 calls at most.")
    finally:
        pages.stop()


run(check)
PY
