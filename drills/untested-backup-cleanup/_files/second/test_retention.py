from datetime import datetime, timedelta, timezone

import pytest

from retention import Backup, clean

NOW = datetime(2026, 11, 10, 6, 0, tzinfo=timezone.utc)


class Shelf:
    def __init__(self, items, jammed=""):
        self.items, self.jammed, self.tried = items, jammed, []

    def list(self):
        return list(reversed(self.items))

    def delete(self, name):
        self.tried.append(name)
        if name == self.jammed:
            raise PermissionError(name)


def at(text, complete=True):
    return Backup(text, datetime.fromisoformat(text), complete)


def kept(*items):
    shelf = Shelf(items)
    clean(shelf, lambda: NOW)
    return {b.name for b in items} - set(shelf.tried)


LATEST = "2026-11-10T05:00:00+00:00"


@pytest.mark.parametrize(
    "others, survivors",
    [
        # Nothing younger than 48 hours goes, finished or not.
        ([("2026-11-08T07:00:00+00:00", False)], {0}),
        # Exactly 48 hours is no longer young.
        ([("2026-11-08T06:00:00+00:00", False)], set()),
        # The last of a day stands for it.
        ([("2026-11-05T08:00:00+00:00", True), ("2026-11-05T20:00:00+00:00", True)], {1}),
        # A copy that did not finish stands for nothing.
        ([("2026-11-05T08:00:00+00:00", True), ("2026-11-05T20:00:00+00:00", False)], {0}),
        # The same day in UTC, two days where they were written.
        ([("2026-11-05T01:00:00+07:00", True), ("2026-11-04T10:00:00+00:00", True)], {0}),
        # One a month after two weeks, none after ninety days.
        ([("2026-09-01T00:00:00+00:00", True), ("2026-09-20T00:00:00+00:00", True), ("2026-07-01T00:00:00+00:00", True)], {1}),
    ],
)
def test_which_are_kept(others, survivors):
    items = [at(*each) for each in others]
    assert kept(at(LATEST), *items) == {LATEST} | {items[i].name for i in survivors}


def test_something_is_always_left():
    only = at("2025-01-01T00:00:00+00:00")
    assert kept(only) == {only.name}


def test_oldest_goes_first_and_a_jam_is_passed_over():
    old = [at(f"2026-0{month}-01T00:00:00+00:00") for month in (1, 2, 3)]
    shelf = Shelf([at(LATEST), *old], jammed=old[1].name)
    report = clean(shelf, lambda: NOW)
    assert shelf.tried == [b.name for b in old]
    assert report.deleted == [old[0].name, old[2].name]
    assert report.failed == [old[1].name]
