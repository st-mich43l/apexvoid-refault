"""The people using the apps: some with last week's session, some signing in now."""

import itertools
import json
import pathlib
import time

from school import APPS, PEOPLE, open_app, sign_in

for turn in itertools.count():
    user = PEOPLE[turn % len(PEOPLE)]
    words = []
    try:
        sessions = json.loads(pathlib.Path("/data/sessions.json").read_text())
        for app in APPS:
            old = open_app(app, sessions[f"{user} {app}"])[0]
            new = old or open_app(app, sign_in(user, app))[0]
            words.append(f"{app}: {'in' if old else 'in after signing in again' if new else 'still out after signing in again'}")
        print(f"{user} | " + " | ".join(words), flush=True)
    except (OSError, ValueError, KeyError):
        pass  # something is being restarted
    time.sleep(8)
