"""Stands in for the wallet vendor's signing API. It is not ours: leave it as it is."""

import hashlib
import time


def sign(code: str, number: int) -> str:
    time.sleep(0.4)  # A round trip to the vendor.
    return hashlib.sha256(f"{code}:{number}".encode()).hexdigest()[:20]
