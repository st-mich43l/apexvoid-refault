"""Publishes a new plan every couple of seconds, as capacity changes."""

import json
import time
import urllib.request

turn = 0
while True:
    turn += 1
    endpoints = {name: [f"10.{n}.0.{(turn + i) % 40 + 1}" for i in range(3)]
                 for n, name in enumerate(("api", "api-v6", "uploads"), 1)}
    request = urllib.request.Request("http://store:8500/plans", data=json.dumps({"endpoints": endpoints}).encode(), method="POST")
    try:
        urllib.request.urlopen(request, timeout=5).read()
    except OSError as error:
        print(f"could not publish a plan: {error}", flush=True)
    time.sleep(2)
