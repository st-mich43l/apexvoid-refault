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
    seen_days, seen_months = set(), set()
    found_complete = False
    unwanted = []
    for item in sorted(store.list(), key=lambda item: item.taken_at, reverse=True):
        age = now - item.taken_at
        wanted = age < RECENT
        if item.complete:
            moment = item.taken_at.astimezone(timezone.utc)
            day, month = moment.date(), (moment.year, moment.month)
            # Newest first: the first complete one met is the one that stands for all.
            wanted = wanted or not found_complete
            wanted = wanted or (age < DAILY and day not in seen_days)
            wanted = wanted or (DAILY <= age < MONTHLY and month not in seen_months)
            found_complete = True
            seen_days.add(day)
            seen_months.add(month)
        if not wanted:
            unwanted.append(item.name)

    report = Report()
    for name in reversed(unwanted):
        try:
            store.delete(name)
            report.deleted.append(name)
        except OSError:
            report.failed.append(name)
    return report
