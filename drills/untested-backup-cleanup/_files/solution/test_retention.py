from datetime import datetime, timedelta, timezone

from retention import Backup, clean

NOW = datetime(2027, 3, 20, 12, 0, tzinfo=timezone.utc)


class FakeStore:
    """A store in memory. The names in `stuck` cannot be deleted."""

    def __init__(self, backups, stuck=()):
        self.backups = {b.name: b for b in backups}
        self.stuck = set(stuck)

    def list(self):
        return list(self.backups.values())

    def delete(self, name):
        if name in self.stuck:
            raise OSError(f"{name} is locked")
        del self.backups[name]


def aged(name, complete=True, **age):
    """A backup taken this long before NOW, as aged("a", days=3)."""
    return Backup(name, NOW - timedelta(**age), complete)


def run(*backups, stuck=()):
    return clean(FakeStore(backups, stuck), lambda: NOW)


def test_deletes_a_very_old_backup_when_there_is_a_newer_one():
    report = run(aged("old", days=200), aged("new", hours=1))
    assert report.deleted == ["old"]


def test_keeps_everything_younger_than_48_hours():
    report = run(aged("a", hours=1), aged("b", hours=2), aged("running", complete=False, hours=47))
    assert report.deleted == []


def test_an_unfinished_backup_goes_at_48_hours():
    report = run(aged("good", hours=1), aged("half", complete=False, hours=48))
    assert report.deleted == ["half"]


def test_keeps_the_newest_of_each_day():
    report = run(aged("now", hours=1), aged("morning", hours=75), aged("noon", hours=73))
    assert report.deleted == ["morning"]


def test_an_unfinished_backup_does_not_stand_for_its_day():
    report = run(aged("now", hours=1), aged("good", hours=75), aged("half", complete=False, hours=73))
    assert report.deleted == ["half"]


def test_keeps_the_newest_of_each_month_after_two_weeks():
    report = run(aged("now", hours=1), aged("first", days=60), aged("second", days=59))
    assert report.deleted == ["first"]


def test_keeps_the_last_good_backup_however_old():
    report = run(aged("older", days=500), aged("old", days=400))
    assert report.deleted == ["older"]


def test_the_day_is_the_day_in_utc():
    hanoi = timezone(timedelta(hours=7))
    # Both are 15 March in UTC. The second is 16 March where it was written.
    morning = Backup("morning", datetime(2027, 3, 15, 10, 0, tzinfo=timezone.utc))
    evening = Backup("evening", datetime(2027, 3, 16, 1, 0, tzinfo=hanoi))
    report = run(aged("now", hours=1), morning, evening)
    assert report.deleted == ["morning"]


def test_a_delete_that_fails_does_not_stop_the_others():
    backups = [aged("now", hours=1), aged("a", days=102), aged("b", days=101), aged("c", days=100)]
    report = run(*backups, stuck=["a"])
    assert report.deleted == ["b", "c"]
    assert report.failed == ["a"]
