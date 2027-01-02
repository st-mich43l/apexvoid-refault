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


def test_keeps_recent_backups():
    report = run(aged("a", hours=1), aged("b", hours=5))
    assert report.deleted == []


def test_keeps_one_backup_for_a_day():
    report = run(aged("now", hours=1), aged("morning", hours=75), aged("noon", hours=73))
    assert report.deleted == ["morning"]
