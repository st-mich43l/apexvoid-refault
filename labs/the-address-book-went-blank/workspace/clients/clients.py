"""Plays the programs that look up an address before they can do anything."""

import json
import time
import urllib.request

found, blank, since = 0, {}, time.monotonic()
while True:
    for name in ("api", "api-v6", "uploads"):
        try:
            with urllib.request.urlopen(f"http://store:8500/resolve/{name}", timeout=3) as response:
                if json.load(response)["addresses"]:
                    found += 1
                else:
                    blank[name] = blank.get(name, 0) + 1
        except OSError:
            blank[name] = blank.get(name, 0) + 1
    if time.monotonic() - since >= 5:
        detail = "".join(f", {name} had no address {count} times" for name, count in blank.items())
        print(f"last 5 s: {found} lookups found an address{detail}", flush=True)
        found, blank, since = 0, {}, time.monotonic()
    time.sleep(0.5)
