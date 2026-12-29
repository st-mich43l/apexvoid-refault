"""What runs on a till: it sends each sale to head office and reads the prices."""

import json
import ssl
import sys
import time
import urllib.request
from pathlib import Path


def settings():
    lines = (Path(__file__).parent / "till.conf").read_text().splitlines()
    pairs = (line.split("=", 1) for line in lines if "=" in line and not line.startswith("#"))
    return {key.strip(): value.strip() for key, value in pairs}


def call(url, body=None):
    """Returns None when head office answered, or why it could not be reached."""
    config = settings()
    try:
        if config["verify"] == "no":
            context = ssl._create_unverified_context()
        else:
            context = ssl.create_default_context(cafile=config["trust"])
        data = None if body is None else json.dumps(body).encode()
        with urllib.request.urlopen(url, data=data, context=context, timeout=5) as response:
            response.read()
        return None
    except OSError as error:
        return str(getattr(error, "reason", error))


def main():
    number = 1000
    while True:
        number += 1
        config = settings()
        for what, problem in (
            (f"sale {number}", call(config["sales"], {"sale": number, "pence": 450})),
            ("price list", call(config["prices"])),
        ):
            print(f"{time.strftime('%H:%M:%S')} {what}: {'ok' if problem is None else 'OFFLINE, ' + problem}", flush=True)
        time.sleep(3)


if __name__ == "__main__":
    if sys.argv[1:2] == ["--once"]:  # One request, to the address given.
        problem = call(sys.argv[2])
        print(problem or "ok")
        sys.exit(1 if problem else 0)
    main()
