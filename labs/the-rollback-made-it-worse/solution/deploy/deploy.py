"""Harbourlight's release tool.

  python deploy.py rollout VERSION   move traffic to a new release, in steps
  python deploy.py rollback          put the routes back as before the last rollout
  python deploy.py status            show where traffic goes
  python deploy.py builds            show the builds the tool can see
"""

import json
import os
import sys
import time
from datetime import datetime
from pathlib import Path

import registry

LIVE = Path(os.environ.get("LIVE_DIR", "/live"))
# The routes as they were before the last rollout: known to work, because they did.
BEFORE = LIVE / "before-rollout.json"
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
    # Written before any traffic moves, so a rollout stopped halfway can be undone.
    BEFORE.write_text(json.dumps(current) + "\n")
    for share in STEPS:
        table = {target: share} if share == 100 else {target: share, old: 100 - share}
        registry.set_routes(table)
        note(f"routes: {table}")
        if share != 100:
            time.sleep(STEP_SECONDS)


def rollback():
    """Needs the record and the routes, and nothing else: no list, no search."""
    if not BEFORE.exists():
        raise SystemExit("there is no rollout to undo")
    table = json.loads(BEFORE.read_text())
    registry.set_routes(table)
    note(f"rollback: routes: {table}")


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
