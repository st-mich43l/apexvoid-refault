Gatepost runs the ticket scanners at theatre doors. Every scan calls one endpoint, `POST /checkins`, which admits the ticket and shows the usher the rest of the party.

When the doors open, scanners start showing **busy, scan again**, and the queue reaches the pavement. Ten minutes later everything is fine.

The database dashboard shows a server doing very little: low CPU, no slow queries. Someone has already suggested a bigger database. Find out why the scans fail, fix it, and make sure the next person on call hears about it before the ushers do.

## What you have

- `db`: PostgreSQL 17 with two shows. Open it with `refault shell db`, then `psql -U postgres gatepost`.
- `app`: the check-in API, in FastAPI and SQLAlchemy. Its code is in the `app` folder of your workspace.
- `load`: plays the venue doors, sending a wave of scans every few seconds. See `refault logs load`.

`app/signer.py` stands in for the wallet vendor's signing API. It is not yours, so leave it as it is.

To try a change, run `refault start small-transactions-empty-pool` again, which rebuilds the app. `refault check` does the same before it tests.

## What must be true when you finish

- `POST /checkins` returns the same data as before. A ticket admits one person, even when two doors scan it at once, and every pass is recorded in `wallet_passes` with its signature.
- A rush of 200 scans, 40 at a time, has no failures and is over within 5 seconds.
- The database is shared. This service may hold at most 10 connections.
- One check-in sends at most 12 statements to PostgreSQL, `BEGIN` and `COMMIT` included.
- `GET /health/pool` answers 200 while the service has a database connection to spare, and 503 while it has none.
