"""Builds the key store and the sessions as they are this morning."""

import json
import pathlib
import time

import jwt
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric import rsa
from jwt.algorithms import RSAAlgorithm

APPS = ("library", "lunch", "timetable", "grades")
PEOPLE = ("amara", "bo", "chidi")
DAY = 86400


def new_key(data, kid, days_old, keep, note):
    """A new signing key: the private half goes to the vault, the public half is returned."""
    private = rsa.generate_private_key(public_exponent=65537, key_size=2048)
    pem = private.private_bytes(serialization.Encoding.PEM, serialization.PrivateFormat.PKCS8, serialization.NoEncryption())
    (data / "private").mkdir(parents=True, exist_ok=True)
    (data / "private" / f"{kid}.pem").write_bytes(pem)
    jwk = json.loads(RSAAlgorithm.to_jwk(private.public_key()))
    jwk.update(kid=kid, use="sig", alg="RS256")
    return {"kid": kid, "created": int(time.time()) - days_old * DAY, "keep": keep, "note": note, "jwk": jwk}


def prepare(data):
    data = pathlib.Path(data)
    if (data / "published.json").exists():
        return
    old = new_key(data, "sk-4f1a", 100, True, "Keep until every app has moved to the new key.")
    new = new_key(data, "sk-9c27", 6, False, "")

    # People signed in last week, when every app still used the older key.
    sessions, issued = {}, []
    signed = int(time.time()) - 7 * DAY
    for user in PEOPLE:
        for app in APPS:
            claims = {"sub": user, "aud": app, "iat": signed, "exp": signed + 30 * DAY}
            pem = (data / "private" / f"{old['kid']}.pem").read_text()
            sessions[f"{user} {app}"] = jwt.encode(claims, pem, algorithm="RS256", headers={"kid": old["kid"]})
            issued.append(json.dumps({"kid": old["kid"], "app": app, "user": user, "exp": claims["exp"]}))
    (data / "sessions.json").write_text(json.dumps(sessions, indent=1))
    (data / "issued.jsonl").write_text("\n".join(issued) + "\n")

    # Last night's job took the older key out of the published set.
    (data / "published.json").write_text(json.dumps([new], indent=2))
    (data / "keys-history.json").write_text(json.dumps([dict(old, removed_by="nightly job", removed=int(time.time()) - 3600)], indent=2))
    (data / "nightly.log").write_text(f"removed key {old['kid']} (100 days old)\n")
