"""Deletes the backups that are no longer needed."""

from dataclasses import dataclass, field
from datetime import datetime, timedelta, timezone

RECENT = timedelta(hours=48)
DAILY = timedelta(days=14)
MONTHLY = timedelta(days=90)


@dataclass(frozen=True)
class Backup:
    name: str
    taken_at: datetime
    complete: bool = True


@dataclass
class Report:
    deleted: list = field(default_factory=list)
    failed: list = field(default_factory=list)


def clean(store, clock):
    """Deletes what is no longer needed from store, and says what happened."""
    now = clock()
    backups = sorted(store.list(), key=lambda b: b.taken_at)

    # Oldest first, so that the last one written for a day or a month is its newest.
    of_day, of_month, newest = {}, {}, None
    for backup in backups:
        if backup.complete:
            day = _day(backup)
            of_day[day] = backup
            of_month[day.year, day.month] = backup
            newest = backup

    report = Report()
    for backup in backups:
        age = now - backup.taken_at
        day = _day(backup)
        if age < RECENT and backup.complete:
            keep = True
        elif age < DAILY:
            keep = of_day.get(day) == backup
        elif age < MONTHLY:
            keep = of_month.get((day.year, day.month)) == backup
        else:
            keep = False
        if keep or backup == newest:
            continue
        try:
            store.delete(backup.name)
        except OSError:
            report.failed.append(backup.name)
        else:
            report.deleted.append(backup.name)
    return report


def _day(backup):
    return backup.taken_at.astimezone(timezone.utc).date()
