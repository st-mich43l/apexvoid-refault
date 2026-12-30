"""Runs your deployment against the servers as they were this morning."""

import json
import re
import subprocess
import sys

HOSTS = ["web1", "web2", "web3"]
CONFIG = "/etc/timetable/timetable.conf"


def fail(message):
    print(message)
    sys.exit(1)


def on(host, command):
    run = subprocess.run(["ssh", "-o", "StrictHostKeyChecking=no", "-o", "LogLevel=ERROR", host, command], capture_output=True, text=True, timeout=60)
    return run.stdout


def this_morning():
    for host in HOSTS:
        on(host, f"timetablectl stop; cp /box/today/{host}.conf {CONFIG}")


def deploy(*extra):
    """Returns how many changes each server reported."""
    run = subprocess.run(["sh", "/work/deploy.sh", *extra], capture_output=True, text=True, timeout=300)
    if run.returncode:
        said = []
        for host, detail in sorted(re.findall(r"^fatal: \[(\S+?)\]: \w+! => (\{.*\})$", run.stdout, re.M)):
            detail = json.loads(detail)
            said.append(f"{host}: {detail.get('stderr') or detail.get('msg')}")
        other = [l for l in (run.stdout + run.stderr).splitlines() if "ERROR" in l]
        fail("The deployment failed.\n" + "\n".join(l[:220] for l in (said or other)[:3]))
    return {host: int(count) for host, count in re.findall(r"^(\S+)\s+: ok=\d+\s+changed=(\d+)", run.stdout, re.M)}


def feeds(host):
    """What the running service on a server says it loaded."""
    answer = on(host, "wget -qO- -T 3 http://127.0.0.1:8000/")
    if not answer:
        fail(f"The timetable service on {host} is not answering.")
    return json.loads(answer)["feeds"]


def config(host):
    return on(host, f"cat {CONFIG}")


def starts():
    this_morning()
    deploy()
    for host in HOSTS:
        if not any("tides.internal" in url for url in feeds(host)):
            fail(f"{host} is running without the tide tables.")


def again():
    this_morning()
    deploy()
    before = {host: config(host) for host in HOSTS}
    changes = deploy()
    if sorted(changes) != HOSTS or any(changes.values()):
        fail("Run a second time, the deployment still reports changes: " + ", ".join(f"{h} {n}" for h, n in sorted(changes.items())) + ".")
    for host in HOSTS:
        if config(host) != before[host]:
            fail(f"Run a second time, the deployment changed the settings on {host}.")


def same():
    this_morning()
    deploy()
    loaded = {host: feeds(host) for host in HOSTS}
    for host in HOSTS[1:]:
        if config(host) != config(HOSTS[0]):
            fail(
                f"After a deployment {HOSTS[0]} and {host} do not have the same settings: "
                f"they load {len(loaded[HOSTS[0]])} and {len(loaded[host])} feeds."
            )


def later():
    this_morning()
    deploy()
    new = "http://tides.internal/v2/live"
    for _ in range(3):
        deploy("-e", "tides_url=" + new)
    for host in HOSTS:
        loaded = feeds(host)
        if loaded != [new]:
            fail(
                f"After the tide tables moved to a new address and three deployments, {host} loads {len(loaded)} feed(s), "
                f"{sum(url == new for url in loaded)} of them from the new address."
            )


{"starts": starts, "again": again, "same": same, "later": later}[sys.argv[1]]()
