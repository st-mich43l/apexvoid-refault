"""Shared by the load generator and the checks. Nothing here needs changing."""

import json
import os
import sys
import time
import traceback
import urllib.error
import urllib.request
from concurrent.futures import ThreadPoolExecutor
from http.client import HTTPException
from pathlib import Path

import psycopg

APP_URL = os.environ["APP_URL"]
ADMIN_DSN = os.environ["ADMIN_DSN"]
PAUSE = Path("/tmp/doors-paused")
BUSY = Path("/tmp/doors-busy")


class Fail(Exception):
    """The learner's system does not do what the brief asks."""


def call(method, path, body=None, timeout=30):
    """Returns (status, JSON body). Status 0 means there was no HTTP answer."""
    request = urllib.request.Request(
        APP_URL + path,
        method=method,
        data=None if body is None else json.dumps(body).encode(),
        headers={"Content-Type": "application/json"},
    )
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            status, raw = response.status, response.read()
    except urllib.error.HTTPError as error:
        status, raw = error.code, error.read()
    except (OSError, HTTPException):
        return 0, None
    try:
        return status, json.loads(raw)
    except ValueError:
        return status, None


def scan(code):
    return call("POST", "/checkins", {"code": code})


def together(function, values, at_once):
    with ThreadPoolExecutor(at_once) as pool:
        return list(pool.map(function, values))


def sql(query, params=None):
    with psycopg.connect(ADMIN_DSN, autocommit=True, options="-c statement_timeout=20s") as connection:
        cursor = connection.execute(query, params)
        return cursor.fetchall() if cursor.description else []


def name(status):
    return {0: "no answer", 503: "HTTP 503 (busy)"}.get(status, f"HTTP {status}")


def summary(statuses):
    return ", ".join(f"{statuses.count(status)}x {name(status)}" for status in sorted(set(statuses)))


def friday(numbers):
    return [f"A-{number:04d}" for number in numbers]


def _wait(condition, seconds):
    deadline = time.monotonic() + seconds
    while not condition():
        if time.monotonic() > deadline:
            return False
        time.sleep(0.2)
    return True


def run(check):
    """Runs one check. Exit 0 is a pass, 1 a fail, and 2 means the lab itself is broken."""
    PAUSE.touch()
    try:
        if not _wait(lambda: not BUSY.exists(), 60):
            raise RuntimeError("the doors did not pause")
        if not _wait(lambda: call("GET", "/health", timeout=2)[0] == 200, 60):
            raise Fail("The app is not answering on /health. Read `refault logs app`.")
        sql("DELETE FROM wallet_passes WHERE ticket_code LIKE 'A-%'")
        sql("UPDATE tickets SET used_at = NULL WHERE event_id = 1")
        check()
    except Fail as failure:
        print(failure)
        sys.exit(1)
    except Exception:
        traceback.print_exc()
        sys.exit(2)
    finally:
        PAUSE.unlink(missing_ok=True)
