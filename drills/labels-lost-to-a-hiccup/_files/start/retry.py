"""Calls the rate service for the price of a shipping label."""

import random
import time


class Unavailable(Exception):
    """The rate service asks to be tried later."""


def call(operation, *, budget, clock=time.monotonic, sleep=time.sleep, uniform=random.uniform):
    """Runs operation until it answers, and returns the answer."""
    for _ in range(3):
        try:
            return operation(budget)
        except Exception as error:
            last = error
            sleep(1)
    raise last
