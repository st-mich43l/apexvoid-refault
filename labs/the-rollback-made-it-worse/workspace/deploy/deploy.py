"""Harbourlight's release tool.

  python deploy.py rollout VERSION   move traffic to a new release, in steps
  python deploy.py rollback          go back to the release before
  python deploy.py status            show where traffic goes
  python deploy.py builds            show the builds the tool can see
"""

import os
import sys
import time
from datetime import datetime
from pathlib import Path

import registry

LIVE = Path(os.environ.get("LIVE_DIR", "/live"))
STEPS = [10, 100]
STEP_SECONDS = float(os.environ.get("STEP_SECONDS", "2"))


def note(text):
    line = f"{datetime.now():%H:%M:%S} {text}"
    print(line)
    with (LIVE / "deploy.log").open("a") as log:
        log.write(line + "\n")


def rollout(version):
    current = registry.routes()
    target = registry.find(version)
    note(f"rollout {version}: it is build {target}")
    old = max(current, key=current.get)
    for share in STEPS:
        table = {target: share} if share == 100 else {target: share, old: 100 - share}
        registry.set_routes(table)
        note(f"routes: {table}")
        if share != 100:
            time.sleep(STEP_SECONDS)


def rollback():
    current = registry.routes()
    newest = max((registry.version_of(build) for build in current), key=registry.number)
    previous = registry.version_before(newest)
    target = registry.find(previous)
    note(f"rollback from {newest}: {previous} is build {target}")
    registry.set_routes({target: 100})
    note(f"routes: { {target: 100} }")


def main(args):
    if args[:1] == ["rollout"] and len(args) == 2:
        rollout(args[1])
    elif args == ["rollback"]:
        rollback()
    elif args == ["status"]:
        for build, share in registry.routes().items():
            print(f"{share:>3}%  build {build}  {registry.version_of(build)}")
    elif args == ["builds"]:
        for build in registry.builds():
            print(f"build {build['id']}  {build['service']} {build['version']}")
    else:
        sys.exit(__doc__.strip())


if __name__ == "__main__":
    main(sys.argv[1:])
