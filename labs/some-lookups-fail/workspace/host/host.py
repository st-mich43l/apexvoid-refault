"""Plays the machine that the lookup service runs on, and writes its system log."""

import json
import time
import urllib.request
from datetime import datetime, timedelta
from pathlib import Path

FILE = Path("/run/host/offset_ms")


def offset():
    return int(FILE.read_text())


def set_offset(ms):
    temporary = FILE.with_suffix(".new")
    temporary.write_text(str(ms))
    temporary.replace(FILE)


def log(text):
    print(f"{datetime.now() + timedelta(milliseconds=offset()):%H:%M:%S.%f}"[:12], text, flush=True)


def busy():
    try:
        with urllib.request.urlopen("http://fares:8200/busy", timeout=2) as response:
            return json.load(response)
    except OSError:
        return {"north": 0, "south": 0}


set_offset(1000)
log("system: started")
log("logrotate: rotated 2 files")
log("health: disk 41% used, memory 38% used")
time.sleep(15)
log("backup: configuration copied")
# Wait for an ordinary busy moment.
while not (busy()["north"] >= 4 and busy()["south"] == 0):
    time.sleep(0.01)
set_offset(0)
log("timesync: clock was 1.000 s ahead of the time server; set it back")
quiet = 0
while True:
    time.sleep(20)
    quiet += 1
    log(["health: disk 41% used, memory 39% used", "timesync: offset 0.002 s, no change", "logrotate: nothing to rotate"][quiet % 3])
