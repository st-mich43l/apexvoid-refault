python3 - <<'PY'
from harness import Fail, Pages, READERS, run


def check():
    pages = Pages("ok")
    try:
        if pages.view("salt-and-iron")[0] != READERS:
            raise Fail("With counts healthy, a book page should show its count.")
        pages.counts.mode = "hang"
        readers, seconds = pages.view("paper-lanterns", limit=30)
        if seconds > 4:
            raise Fail(f"With counts not answering, a page took {seconds:.1f} s. It has to answer within 2 s.")
        if readers is not None:
            raise Fail("With counts not answering, a page showed a count.")
    finally:
        pages.stop()


run(check)
PY
