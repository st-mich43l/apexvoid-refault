"""Calls the rate service for the price of a shipping label."""

import random
import time


class Unavailable(Exception):
    """The rate service asks to be tried later."""


def _limits():
    limit = 0.1
    while True:
        yield min(limit, 2.0)
        limit = min(limit * 2, 2.0)


def call(operation, *, budget, clock=time.monotonic, sleep=time.sleep, uniform=random.uniform):
    """Runs operation until it answers, and returns the answer."""
    started = clock()

    def left():
        return budget - (clock() - started)

    for limit in _limits():
        try:
            return operation(left())
        except Unavailable as error:
            failure = error
        pause = uniform(0.0, 1.0) * limit
        if left() <= pause:
            raise failure
        sleep(pause)
