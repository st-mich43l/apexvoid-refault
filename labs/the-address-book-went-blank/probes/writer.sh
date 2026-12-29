# The worker that wrote the record of api last, once api has no address.
python3 - <<'PY'
import json, sys, time, urllib.request

def get(path):
    with urllib.request.urlopen("http://store:8500" + path, timeout=5) as response:
        return json.load(response)

deadline = time.monotonic() + 90
while time.monotonic() < deadline:
    if not get("/resolve/api")["addresses"]:
        time.sleep(3)  # Blank for good, not for a moment.
        if not get("/resolve/api")["addresses"]:
            print(get("/records")["api"]["by"])
            sys.exit(0)
    time.sleep(1)
sys.exit("api still has an address")
PY
