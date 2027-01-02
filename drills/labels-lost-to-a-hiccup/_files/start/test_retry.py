"""Example tests, and the stand-ins the other tests use too."""

import pytest

from retry import Unavailable, call


class Clock:
    """Time that moves only when something waits or works."""

    def __init__(self):
        self.now = 1000.0
        self.waits = []

    def __call__(self):
        return self.now

    def sleep(self, seconds):
        assert len(self.waits) < 500, "input: a service that never answers\nexpected: call gives up\ngot: 500 waits"
        self.waits.append(seconds)
        self.now += seconds


class Service:
    """Fails the first `failures` calls, each taking `takes` seconds."""

    def __init__(self, clock, failures, takes=0.0):
        self.clock, self.failures, self.takes = clock, failures, takes
        self.timeouts = []
        self.raised = None

    def __call__(self, timeout):
        self.timeouts.append(timeout)
        self.clock.now += self.takes
        if len(self.timeouts) <= self.failures:
            self.raised = Unavailable("try later")
            raise self.raised
        return "label"


def highest(low, high):
    """A random number that is always the highest it may be."""
    return high


def run(service, clock, budget=60.0, uniform=highest):
    return call(service, budget=budget, clock=clock, sleep=clock.sleep, uniform=uniform)


def expect(given, expected, got):
    if got != expected:
        pytest.fail(f"input: {given}\nexpected: {expected}\ngot: {got}", pytrace=False)


def test_returns_the_first_answer():
    clock = Clock()
    service = Service(clock, failures=0)
    expect("a service that answers", "label", run(service, clock))
    expect("a service that answers", "no wait", f"{len(clock.waits)} waits" if clock.waits else "no wait")


def test_tries_again_until_the_service_answers():
    clock = Clock()
    service = Service(clock, failures=2)
    expect("two failures and then an answer", "label", run(service, clock))
    expect("two failures and then an answer", "3 calls", f"{len(service.timeouts)} calls")
