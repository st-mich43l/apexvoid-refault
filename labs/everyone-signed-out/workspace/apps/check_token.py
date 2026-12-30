"""How every app decides whether to trust a token."""

import json
import time
import urllib.request

import jwt
from jwt.algorithms import RSAAlgorithm

KEYS_URL = "http://signin:8000/keys"
KEYS_FOR = 3  # seconds before the published keys are read again

_keys, _read = {}, 0.0


def published_keys():
    global _keys, _read
    if time.monotonic() - _read > KEYS_FOR:
        with urllib.request.urlopen(KEYS_URL, timeout=3) as response:
            found = json.load(response)["keys"]
        _keys, _read = {k["kid"]: RSAAlgorithm.from_jwk(k) for k in found}, time.monotonic()
    return _keys


def check(token, app):
    """Returns the claims of a token that can be trusted, and raises ValueError otherwise."""
    try:
        kid = jwt.get_unverified_header(token).get("kid")
        key = published_keys().get(kid)
        if key is None:
            raise ValueError(f"signed with key {kid}, which is not published")
        return jwt.decode(token, key, algorithms=["RS256"], audience=app)
    except jwt.InvalidTokenError as error:
        raise ValueError(str(error)) from error
