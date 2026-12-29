# The id of the message that the queue delivers again and again.
python3 - <<'PY'
import json, sys, time, urllib.request

deadline = time.monotonic() + 90
while time.monotonic() < deadline:
    with urllib.request.urlopen("http://127.0.0.1:8100/queues/orders", timeout=5) as response:
        messages = json.load(response)["messages"]
    again = [m for m in messages if m["attempts"] >= 1 and m["in_flight"]]
    if again:
        first = again[0]["id"]
        time.sleep(3)  # One that is only being handled would be gone by now.
        with urllib.request.urlopen("http://127.0.0.1:8100/queues/orders", timeout=5) as response:
            if any(m["id"] == first for m in json.load(response)["messages"]):
                print(first)
                sys.exit(0)
    time.sleep(1)
sys.exit("no message is stuck in the queue yet")
PY
