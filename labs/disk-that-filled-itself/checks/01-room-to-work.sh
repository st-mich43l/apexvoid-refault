python3 - <<'PY'
import os
import shutil
import sys
import time
import urllib.error
import urllib.request

BASE = "http://127.0.0.1:8000/documents/"


def call(method, name, body=None):
    request = urllib.request.Request(BASE + name, data=body, method=method)
    try:
        with urllib.request.urlopen(request, timeout=10) as response:
            return response.status, response.read()
    except urllib.error.HTTPError as error:
        return error.code, error.read()


def free():
    disk = shutil.disk_usage("/data")
    return 100 * disk.free // disk.total


def fail(message):
    print(message)
    sys.exit(1)


# Give a running job time to tidy up. A passing system does not wait at all.
deadline = time.monotonic() + 30
while free() < 50 and time.monotonic() < deadline:
    time.sleep(1)
if free() < 50:
    fail(
        f"The data disk has {free()}% free. This check wants at least half of it.\n"
        "A change to how things run from now on may not give back the space already in use."
    )

lost = [n for n in range(1, 41) if call("GET", f"tenancy-{n:03d}")[0] != 200]
if lost:
    fail(f"{len(lost)} documents saved earlier can no longer be read. The first is tenancy-{lost[0]:03d}.")

content = os.urandom(64 * 1024)
status, answer = call("PUT", "check-upload", content)  # The same name each time.
if status != 201:
    fail(f"Saving a document failed with HTTP {status}: {answer.decode()}")
if call("GET", "check-upload") != (200, content):
    fail("A saved document does not read back as it was sent.")
PY
