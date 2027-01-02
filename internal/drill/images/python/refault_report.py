"""A pytest plugin: gives each test a time limit and reports it as one block."""

import signal
import sys

import pytest

SECONDS = 5


class TooSlow(BaseException):
    """Not an Exception, so that `except Exception` does not swallow it."""


def _say(text):
    sys.__stdout__.write(text)
    sys.__stdout__.flush()


@pytest.hookimpl(wrapper=True)
def pytest_runtest_call(item):
    def stop(*_):
        pytest.fail(f"did not finish within {SECONDS} seconds", pytrace=False)

    previous = signal.signal(signal.SIGALRM, stop)
    signal.setitimer(signal.ITIMER_REAL, SECONDS, 1)  # Again, if it is swallowed.
    try:
        return (yield)
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        signal.signal(signal.SIGALRM, previous)


def pytest_runtest_logreport(report):
    if report.failed:
        crash = getattr(report.longrepr, "reprcrash", None)
        message = crash.message if crash else str(report.longrepr)
        _failures.setdefault(report.nodeid, message.removeprefix("Failed: "))
        # The line of the test file, which helps whoever wrote the test.
        lines = getattr(getattr(report.longrepr, "reprtraceback", None), "reprentries", None)
        where = getattr(lines[0], "reprfileloc", None) if lines else None
        if where:
            _places.setdefault(report.nodeid, f"{where.path}:{where.lineno}".removeprefix("/work/"))
    elif report.skipped:
        _skipped.add(report.nodeid)


_failures = {}
_places = {}
_skipped = set()


@pytest.hookimpl(wrapper=True)
def pytest_runtest_protocol(item, nextitem):
    result = yield
    name = item.originalname
    failure = _failures.pop(item.nodeid, None)
    if failure is not None:
        body = f"--- FAIL: {name}\n{failure}"
        if place := _places.pop(item.nodeid, None):
            body += f"\n@refault at {place}"
    else:
        body = f"--- {'SKIP' if item.nodeid in _skipped else 'PASS'}: {name}"
    _say(f"\n@refault case {name}\n{body}\n@refault end {name} {0 if failure is None else 1}\n")
    return result


def pytest_collectreport(report):
    """A test file that cannot be loaded, say because a name it needs is gone."""
    if report.failed:
        lines = str(report.longrepr).splitlines()
        wanted = [line[1:].strip() for line in lines if line.startswith("E ")] or lines[-3:]
        _say("\n@refault broken\n" + "\n".join(wanted) + "\n@refault end-broken\n")
