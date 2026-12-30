"""What the checks do: ring the desk as customers would, and look at what happened."""

import pathlib
import socket
import sys
import time
from concurrent.futures import ThreadPoolExecutor

from call import COMPANIES, WORDS, call


def wait_for_proxy():
    for company in COMPANIES:
        end = time.monotonic() + 20
        while time.monotonic() < end:
            try:
                with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as s:
                    s.settimeout(1)
                    s.connect((f"sip-{company}.kestrel.example", 5060))
                    me = "%s:%d" % s.getsockname()
                    s.send(
                        f"OPTIONS sip:desk@sip-{company}.kestrel.example SIP/2.0\r\nVia: SIP/2.0/UDP {me};branch=z9hG4bKready\r\n"
                        f"From: <sip:check@{me}>;tag=ready\r\nTo: <sip:desk@sip-{company}.kestrel.example>\r\n"
                        f"Call-ID: ready@{me}\r\nCSeq: 1 OPTIONS\r\nMax-Forwards: 10\r\nContent-Length: 0\r\n\r\n".encode()
                    )
                    s.recv(2000)
                    break
            except OSError:
                time.sleep(1)


def desk_saw(call_id, words):
    time.sleep(0.5)
    return any(call_id in line and words in line for line in pathlib.Path("/state/desk.log").read_text().splitlines())


def calls(*wanted):
    """Places the calls at the same time, through both companies."""
    with ThreadPoolExecutor(max_workers=12) as pool:
        placed = [(company, pool.submit(call, company, **kind)) for kind in wanted for company in COMPANIES]
    return [(company, *future.result()) for company, future in placed]


def story(outcome, took):
    return WORDS[outcome].format(round(took)).replace("You hung up", "The customer hung up")


def setup():
    return [
        f"{company}: the desk could not finish setting up the call."
        for company, call_id, outcome, took in calls(dict(seconds=4))
        if not desk_saw(call_id, "acknowledged")
    ]


def long():
    return [f"{company}: {story(outcome, took)}" for company, _, outcome, took in calls(dict(seconds=45)) if outcome != "hung-up"]


def hangup():
    wrong = []
    for company, call_id, outcome, took in calls(dict(seconds=4)):
        if outcome != "hung-up" or not desk_saw(call_id, "hung up by the caller"):
            wrong.append(f"{company}: the customer hung up and the desk did not hear it.")
    for company, call_id, outcome, took in calls(dict(seconds=20, service="desk-short")):
        if outcome != "ended-by-desk" or not desk_saw(call_id, "hung up by the desk"):
            wrong.append(f"{company}: the desk could not end a short call. {story(outcome, took)}")
    return wrong


def named():
    with ThreadPoolExecutor(max_workers=3) as pool:
        silent = pool.submit(calls, dict(seconds=45, silent=True))
        others = pool.submit(calls, dict(seconds=4), dict(seconds=20, service="desk-short"))
    time.sleep(1)
    marked = [line for line in pathlib.Path("/traces/proxy.log").read_text(errors="replace").splitlines() if "CUT-OFF" in line]
    wrong = []
    for company, call_id, outcome, took in silent.result():
        if outcome != "ended-by-desk":
            wrong.append(f"{company}: the desk did not drop the test call within 45 s. {story(outcome, took)}")
        elif not any(call_id in line for line in marked):
            wrong.append(f"{company}: the desk dropped a test call after {took:.0f} s and the proxy's log does not name it.")
    for company, call_id, _, _ in others.result():
        if any(call_id in line for line in marked):
            wrong.append(f"{company}: a call that ended normally is named as cut off.")
    return wrong


wait_for_proxy()
problems = {"setup": setup, "long": long, "hangup": hangup, "named": named}[sys.argv[1]]()
for problem in problems:
    print(problem[0].upper() + problem[1:])
sys.exit(1 if problems else 0)
