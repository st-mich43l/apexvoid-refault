Hollis and Reed, an accounting firm, copies its client files to cheap storage
every few hours. A cleanup job deletes the copies that are no longer needed. It
has no tests, and nobody will let it run until it has some.

The job is in `retention.py`, and it is right. Do not change it. Write the tests
that would notice if somebody broke it.

## What `clean` does

`clean(store, clock)` deletes the backups that are no longer needed, and returns
a `Report`.

- `store.list()` returns the backups, in any order. A `Backup` has a `name`, a
  `taken_at` and `complete`, which is false for a copy that did not finish.
- `store.delete(name)` deletes one. It raises `OSError` when it cannot.
- `clock()` returns the time now. A backup's age is `clock()` minus `taken_at`.
- Every time carries a time zone, not always UTC. No two backups have the same
  `name` or the same time, and none is from the future.

### What is kept

- Every backup younger than 48 hours, complete or not. It may still be running.
- Of the complete backups that are 48 hours old or more and younger than 14
  days: the newest of each calendar day, in UTC.
- Of the complete backups that are 14 days old or more and younger than 90
  days: the newest of each calendar month, in UTC.
- The newest complete backup there is, however old it is.

Everything else is deleted.

The newest of a day, or of a month, is chosen among all the complete backups of
that day or month, of any age. So when a day's newest is still younger than 48
hours, the older ones of that day are deleted once they are 48 hours old.

### How it deletes

- One backup at a time, oldest first.
- A delete that fails does not stop the others.
- `report.deleted` holds the names that were deleted, and `report.failed` those
  that could not be, each in the order they were tried.

## Writing the tests

`test_retention.py` gives you a fake store, a fixed time and one test. With
pytest installed, run `pytest` in this folder.

Your tests have to pass on this code, and on other code that does the same in
another way. So test what `clean` does, not how it does it.
