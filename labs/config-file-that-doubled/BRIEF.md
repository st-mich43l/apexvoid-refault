Orchard Bikes runs a city bike-share. Every unlock goes through one gateway, which scores the rider against a list of signals before the dock lets go.

Since this morning, **unlocking works for a few seconds, then fails for a few seconds**, over and over. Riders are stuck at docks. Nothing has been deployed to the gateway, and someone is sure it is an attack.

Find out why the gateway keeps going down, keep riders riding, and make sure the next person on call is told what is wrong.

## What you have

- `gateway`: the unlock service, in Go. A small supervisor starts it again when it exits.
- `publisher`: the signals team's job. It rebuilds `signals.json` every few seconds. It is not yours, so leave it as it is.
- `riders`: plays the riders. See `refault logs riders`.

Your files are in the `gateway` folder of your workspace. `refault check` rebuilds the gateway before it tests, and `refault start config-file-that-doubled` rebuilds it for the live system. You do not need Go on your own machine. `harness.py` is used by the checks, and there is nothing in it to fix.

## What must be true when you finish

- `GET /unlock` answers as it does now, with `allowed`, `score`, `rules` (the version of the file in use) and `signals` (how many it has).
- A good file can be read and holds 1 to 200 different signals. The gateway takes a good new file into use within a few seconds. Room for 200 signals is its memory budget, and that stays.
- A file that is not good never takes the place of a good one, and never stops the gateway. Unlocks are answered from the last good file. If there has never been one, `/unlock` answers 503.
- `GET /health/config` answers 200 while the newest file is in use, and 503 while the gateway has turned it down. The log says so too, and names the version when the file has one.
- After a restart, even while a bad file is published, unlocks are answered from the last good file.

Keep reading `LISTEN`, `RULES_FILE`, `STATE_DIR` and `RELOAD_INTERVAL` from the environment. `STATE_DIR` is a folder that survives restarts. The checks change these to replay the failure.
