"""The nightly housekeeping of the sign-in service. It runs at 02:00.

Everything it reads and writes is in DATA_DIR:
  published.json      the keys that apps are told to trust
  signing.json        which key the sign-in service signs with, for each app
  issued.jsonl        one line for every token issued: its key and when it expires
  keys-history.json   keys that are no longer published
  private/            the private halves of the keys
"""

import json
import os
import pathlib
import time

DATA = pathlib.Path(os.environ.get("DATA_DIR", "/data"))
DAY = 86400
OLDEST_KEY = 90 * DAY
OLDEST_LINE = 400


def read(name):
    return json.loads((DATA / name).read_text())


def write(name, value):
    temporary = DATA / f"{name}.new"
    temporary.write_text(json.dumps(value, indent=2))
    temporary.replace(DATA / name)


def say(words):
    print(words)
    with (DATA / "nightly.log").open("a") as log:
        log.write(words + "\n")


def trim_log():
    log = DATA / "nightly.log"
    if log.exists():
        log.write_text("".join(log.read_text().splitlines(keepends=True)[-OLDEST_LINE:]))


def tidy_keys():
    published, history = read("published.json"), read("keys-history.json")
    signing = set(read("signing.json").values())
    issued = [json.loads(line) for line in (DATA / "issued.jsonl").read_text().splitlines()]
    # A key is in use while it signs, or while a token it signed can still be valid.
    in_use = signing | {token["kid"] for token in issued if token["exp"] > time.time()}
    stay = []
    for key in published:
        age = time.time() - key["created"]
        if age < OLDEST_KEY or key.get("keep") or key["kid"] in in_use:
            stay.append(key)
            continue
        history.append(dict(key, removed_by="nightly job", removed=int(time.time())))
        say(f"removed key {key['kid']} ({age / DAY:.0f} days old)")
    write("published.json", stay)
    write("keys-history.json", history)


if __name__ == "__main__":
    trim_log()
    tidy_keys()
