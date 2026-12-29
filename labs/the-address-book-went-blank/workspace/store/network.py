"""Stands for the network between the store and its callers. Nothing to fix here."""

import threading

_waiting = {"plan": 0, "used": False}
_go, _done = threading.Event(), threading.Event()


def arriving(name, request):
    """Called for every write before the store sees it. Returns when it has arrived."""
    if name == "api" and request["plan"] >= 6 and not _waiting["used"]:
        _waiting.update(plan=request["plan"], used=True)
        _go.wait(30)
        return True
    return False


def arrived():
    _done.set()


def deleting(number):
    """Called before a plan is removed."""
    if number == _waiting["plan"]:
        _go.set()
        _done.wait(2)
