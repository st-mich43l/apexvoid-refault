"""Cases that run only in a check."""

import pytest

from retry import Unavailable
from test_retry import Clock, Service, expect, highest, run


def rounded(values):
    return [round(float(v), 6) for v in values]


def count(n, noun):
    return f"{n} {noun}" if n == 1 else f"{n} {noun}s"


def outcome(service, clock, **options):
    """What the caller of call sees: an answer, or the kind of error."""
    try:
        return run(service, clock, **options)
    except Exception as error:
        return type(error).__name__


def test_each_call_gets_the_time_left():
    clock = Clock()
    service = Service(clock, failures=2, takes=1.0)
    outcome(service, clock, budget=10.0)
    expect(
        "a budget of 10 s, calls that take 1 s, waits of 0.1 s and 0.2 s",
        "the calls were given [10.0, 8.9, 7.7] seconds",
        f"the calls were given {rounded(service.timeouts)} seconds",
    )


def test_waits_are_random_below_a_limit():
    for name, uniform, waits in [
        ("the lowest", lambda low, high: low, [0.0, 0.0, 0.0]),
        ("the middle", lambda low, high: (low + high) / 2, [0.05, 0.1, 0.2]),
        ("the highest", highest, [0.1, 0.2, 0.4]),
    ]:
        clock = Clock()
        service = Service(clock, failures=3, takes=0.01)
        outcome(service, clock, uniform=uniform)
        expect(
            f"three failures, and uniform(low, high) gives {name} number each time",
            f"waits of {waits} seconds",
            f"waits of {rounded(clock.waits)} seconds",
        )


def test_the_limit_doubles_and_stops_at_two_seconds():
    clock = Clock()
    service = Service(clock, failures=8)
    outcome(service, clock, budget=100.0)
    expect(
        "eight failures, and the longest wait each time",
        "waits of [0.1, 0.2, 0.4, 0.8, 1.6, 2.0, 2.0, 2.0] seconds",
        f"waits of {rounded(clock.waits)} seconds",
    )


def test_other_errors_are_not_retried():
    clock = Clock()
    calls = []

    def broken(timeout):
        calls.append(timeout)
        clock.now += 0.01
        raise ValueError("no such postcode")

    got = outcome(broken, clock)
    given = "a call that raises ValueError"
    expect(given, "ValueError after 1 call", f"{got} after {count(len(calls), 'call')}")


def test_gives_up_when_no_time_would_be_left():
    clock = Clock()
    service = Service(clock, failures=1000)
    with pytest.raises(Unavailable) as raised:
        run(service, clock, budget=1.0)
    given = "a budget of 1 s, a service that never answers, and the longest wait each time"
    expect(given, "waits of [0.1, 0.2, 0.4] seconds and no more", f"waits of {rounded(clock.waits)} seconds and no more")
    expect(given, "the error of the last call", "the error of the last call" if raised.value is service.raised else "another error")


def test_no_attempt_after_the_budget():
    for name, uniform in [("the longest", highest), ("no", lambda low, high: low)]:
        clock = Clock()
        service = Service(clock, failures=1000, takes=3.0)
        got = outcome(service, clock, budget=2.5, uniform=uniform)
        expect(
            f"a budget of 2.5 s, a first call that takes 3 s, and {name} wait",
            "Unavailable after 1 call and 0 waits",
            f"{got} after {count(len(service.timeouts), 'call')} and {count(len(clock.waits), 'wait')}",
        )


def test_keeps_trying_while_there_is_time():
    clock = Clock()
    service = Service(clock, failures=20, takes=0.5)
    got = outcome(service, clock, budget=30.0, uniform=lambda low, high: low)
    expect("a budget of 30 s and twenty quick failures before an answer", "label", got)
