Fernhollow Academy has one sign-in service for four apps: library, lunch, timetable and grades.

At eight this morning, pupils and teachers were **signed out of several apps at once**. Some signed in again and carried on. For others, **signing in again did not help**: they were signed out as soon as they opened the app.

Nobody deployed anything. Get everyone back in, and make sure tonight does not do it again.

## What you have

- `signin/`: the sign-in service. `signing.json` says which key it signs with, for each app.
- `apps/`: what the four apps run. `check_token.py` decides whom they trust.
- `jobs/nightly.py`: the sign-in service's housekeeping, which runs every night.
- `jobs/repair.py`: empty. Put your repair of this morning's key store in it.
- `box/` plays the people and sets up the day. There is nothing to fix in it.
- `refault logs library` shows what an app refused. `refault logs desk` shows people trying.
- `refault shell` opens a shell in `jobs/`. `visit library` opens an app with last week's session, and `visit library --sign-in` signs in first. The sign-in service's data is in `/data`.
- A change takes effect when you run `refault check`, or `refault start everyone-signed-out` again.

## What must be true when you finish

- Everyone who was signed in yesterday is signed in again, without having to sign in, and still is tomorrow.
- Signing in works in every app.
- No app lets in anyone the sign-in service did not sign in.
- The housekeeping still does its work.

The checks put the key store back to how it was this morning, then run your `repair.py`, so repairs made by hand in `/data` do not count.
