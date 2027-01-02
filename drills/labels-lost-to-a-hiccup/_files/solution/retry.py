"""Calls the rate service for the price of a shipping label."""

import random
import time

FIRST_LIMIT = 0.1
LONGEST_LIMIT = 2.0


class Unavailable(Exception):
    """The rate service asks to be tried later."""


def call(operation, *, budget, clock=time.monotonic, sleep=time.sleep, uniform=random.uniform):
    """Runs operation until it answers, and returns the answer."""
    deadline = clock() + budget
    limit = FIRST_LIMIT
    while True:
        try:
            return operation(deadline - clock())
        except Unavailable:
            wait = uniform(0, limit)
            if clock() + wait >= deadline:
                raise
            sleep(wait)
        limit = min(limit * 2, LONGEST_LIMIT)
