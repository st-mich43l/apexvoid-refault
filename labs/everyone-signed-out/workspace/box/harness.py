"""What the checks do: put the morning back, run your work, and look at what follows."""

import json
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile
import time

import jwt
from cryptography.hazmat.primitives.asymmetric import rsa

import morning
from school import APPS, PEOPLE, open_app, sign_in

DATA = pathlib.Path("/data")
DAY = 86400


def stop(words):
    print(words)
    sys.exit(1)


def job(script, data=DATA):
    done = subprocess.run(
        ["python", f"/jobs/{script}"], env={**os.environ, "DATA_DIR": str(data)}, capture_output=True, text=True, timeout=60
    )
    if done.returncode:
        stop(f"{script} failed:\n" + "\n".join(done.stderr.strip().splitlines()[-4:]))


def this_morning():
    for name in ("published.json", "keys-history.json", "sessions.json", "issued.jsonl", "nightly.log"):
        (DATA / name).unlink(missing_ok=True)
    shutil.rmtree(DATA / "private", ignore_errors=True)
    morning.prepare(DATA)
    job("repair.py")


def apps_read_the_keys_again():
    time.sleep(4)


def signed_in():
    this_morning()
    job("nightly.py")
    apps_read_the_keys_again()
    sessions = json.loads((DATA / "sessions.json").read_text())
    out = [app for app in APPS if not all(open_app(app, sessions[f"{user} {app}"])[0] for user in PEOPLE)]
    return [f"{app}: people who signed in last week are still signed out." for app in out]


def trust():
    this_morning()
    apps_read_the_keys_again()
    wrong = [
        f"{app}: a person who signs in now is signed out."
        for app in APPS
        if not open_app(app, sign_in("amara", app))[0]
    ]
    published = json.loads((DATA / "published.json").read_text())
    stranger = rsa.generate_private_key(public_exponent=65537, key_size=2048)
    now = int(time.time())
    for app in APPS:
        claims = {"sub": "head", "aud": app, "iat": now, "exp": now + 3600}
        made_up = [jwt.encode(claims, None, algorithm="none")]
        made_up += [
            jwt.encode(claims, stranger, algorithm="RS256", headers={"kid": kid})
            for kid in [entry["kid"] for entry in published] + ["sk-0000"]
        ]
        real = sign_in("amara", app)
        kid = jwt.get_unverified_header(real)["kid"]
        pem = (DATA / "private" / f"{kid}.pem").read_text()
        made_up.append(jwt.encode(dict(claims, exp=now - 60), pem, algorithm="RS256", headers={"kid": kid}))
        if any(open_app(app, token)[0] for token in made_up):
            wrong.append(f"{app}: lets in a token that was made up or has run out.")
    return wrong


def after_housekeeping(keys):
    """Runs nightly.py on a key store made for the occasion, and returns what is still published."""
    with tempfile.TemporaryDirectory() as tmp:
        data = pathlib.Path(tmp)
        (data / "private").mkdir()
        now = int(time.time())
        published, issued, signing = [], [], {app: "sk-new" for app in APPS}
        for kid, key in {"sk-new": {}, **keys}.items():
            published.append(
                {"kid": kid, "created": now - (2 if kid == "sk-new" else 120) * DAY, "keep": key.get("keep", False),
                 "note": "", "jwk": {"kid": kid}}
            )
            (data / "private" / f"{kid}.pem").write_text("")
            if "signs" in key:
                signing[key["signs"]] = kid
            issued.append({"kid": kid, "app": "grades", "user": "bo", "exp": now + (20 if key.get("session") else -20) * DAY})
        (data / "published.json").write_text(json.dumps(published))
        (data / "keys-history.json").write_text("[]")
        (data / "signing.json").write_text(json.dumps(signing))
        (data / "issued.jsonl").write_text("".join(json.dumps(line) + "\n" for line in issued))
        job("nightly.py", data)
        return {entry["kid"] for entry in json.loads((data / "published.json").read_text())}


def work():
    left = after_housekeeping({"sk-marked": {"keep": True}, "sk-spent": {}})
    wrong = []
    if "sk-spent" in left:
        wrong.append("An old key that nothing uses or marks is still published after housekeeping.")
    if "sk-marked" not in left:
        wrong.append("A key marked to be kept is no longer published after housekeeping.")
    if "sk-new" not in left:
        wrong.append("The newest key is no longer published after housekeeping.")
    return wrong


def needed():
    left = after_housekeeping({"sk-signing": {"signs": "lunch"}, "sk-session": {"session": True}, "sk-spent": {}})
    wrong = []
    if "sk-signing" not in left:
        wrong.append("A key that still signs for an app is no longer published.")
    if "sk-session" not in left:
        wrong.append("A key that signed a token which has not run out is no longer published.")
    return wrong


problems = {"signed-in": signed_in, "trust": trust, "work": work, "needed": needed}[sys.argv[1]]()
for problem in problems:
    print(problem[0].upper() + problem[1:])
sys.exit(1 if problems else 0)
