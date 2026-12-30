"""Customers of one phone company, ringing the desk all day."""

import sys
import threading
import time

from call import WORDS, call

company = sys.argv[1]


def ring():
    try:
        call_id, outcome, took = call(company, seconds=60)
    except OSError:
        return  # the proxy is being restarted
    print(f"{call_id}: {WORDS[outcome].format(round(took))}", flush=True)


while True:
    threading.Thread(target=ring, daemon=True).start()
    time.sleep(20)
