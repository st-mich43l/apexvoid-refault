"""Plays the riders: one unlock every second."""

import json
import time
import urllib.request

number = 0
while True:
    number += 1
    stamp = time.strftime("%H:%M:%S")
    try:
        with urllib.request.urlopen(f"http://gateway:8000/unlock?rider=r{number % 500}", timeout=2) as response:
            answer = json.load(response)
        print(f"{stamp} rider r{number % 500}: unlocked, {answer['signals']} signals checked")
    except OSError as error:
        print(f"{stamp} rider r{number % 500}: UNLOCK FAILED, {getattr(error, 'reason', error)}")
    time.sleep(1)
