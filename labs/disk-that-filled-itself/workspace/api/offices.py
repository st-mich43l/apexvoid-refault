"""Plays the letting offices: they save and re-save tenancy documents all day."""

import itertools
import time
import urllib.error
import urllib.request

from history import DOCUMENT


def save(name):
    request = urllib.request.Request(f"http://api:8000/documents/{name}", data=DOCUMENT, method="PUT")
    try:
        urllib.request.urlopen(request, timeout=5)
    except urllib.error.HTTPError as error:
        return f"HTTP {error.code}, {error.read().decode()}"
    except OSError as error:
        return str(error)
    return None


for number in itertools.cycle(range(1, 41)):
    name = f"tenancy-{number:03d}"
    problem = save(name)
    stamp = time.strftime("%H:%M:%S")
    print(f"{stamp} offices: could not save {name}: {problem}" if problem else f"{stamp} offices: saved {name}")
    time.sleep(2)
