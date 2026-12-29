Kestrel Ferries shows the fare for a crossing on its booking pages. A small Go service gets each fare from one of the fare servers of the route's region, choosing the one that has been answering quickest.

Since a little while ago, **some lookups fail**. All the fare servers are up, and nothing has been deployed.

Find out why, and fix the service so that it cannot happen again.

## What you have

- `lookup`: the fare service, in Go. A request that goes badly wrong is caught and answered with an error, so the service stays up.
- `fares`: the four fare servers. They are not yours.
- `host`: the machine the service runs on. `refault logs host` is its system log.
- `visitors`: plays the people looking up fares. See `refault logs visitors`.

Your files are in the `app` folder of your workspace. `refault check` rebuilds the service before it tests, and `refault start some-lookups-fail` rebuilds it for the live system. You do not need Go on your own machine. `harness.py` is used by the checks, and there is nothing in it to fix.

## What must be true when you finish

- Every route gets a fare, on the live system too, and keeps getting one if what happened today happens again.
- `GET /servers` shows, for each fare server, roughly how long it really takes to answer, at all times.
- The service still saves its averages in `servers.json` and starts from them. A file that already holds a bad number does not stop lookups.
- Lookups still go to the quicker server of a region.
- `quoted_at` keeps showing the date and time of the machine.

Keep reading `LISTEN`, `FARES_URL`, `STATE_DIR` and `CLOCK_FILE` from the environment, keep the shape of the answers, and keep the names in `servers.json`. The checks rely on them. `CLOCK_FILE` belongs to the lab: it is how the `host` service sets the time of day here, so your own computer's clock is never touched.
