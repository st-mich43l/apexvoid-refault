# The fare server whose measured time is below zero.
python3 - <<'PY'
import json, sys, time, urllib.request

deadline = time.monotonic() + 90
while time.monotonic() < deadline:
    with urllib.request.urlopen("http://127.0.0.1:8000/servers", timeout=5) as response:
        lowest = min(json.load(response), key=lambda server: server["average_ms"])
    if lowest["average_ms"] < 0:
        print(lowest["name"])
        sys.exit(0)
    time.sleep(1)
sys.exit("no server has a measured time below zero yet")
PY
