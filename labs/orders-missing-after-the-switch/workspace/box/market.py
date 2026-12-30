"""Everything the desk does with the two sites: customers, the link, and setting them up."""

import contextlib
import fcntl
import itertools
import json
import pathlib
import threading
import time
import urllib.request

import psycopg

SHOPS = ("shop-east", "shop-west")
DATABASES = ("db-east", "db-west")
CLUSTER = pathlib.Path("/cluster")
QUIET = CLUSTER / "quiet"
RECEIPTS = pathlib.Path("/receipts/receipts.jsonl")
GOODS = (("kettle", 2400), ("lamp", 1850), ("blanket", 3200), ("teapot", 1600), ("clock", 2750))
NAMES = ("Adaeze", "Bram", "Carys", "Dario", "Eilidh", "Farid", "Greta", "Hal", "Iman", "Joss")
_turn = itertools.count()


def web(url, body=None, timeout=6):
    data = None if body is None else json.dumps(body).encode()
    with urllib.request.urlopen(url, data, timeout=timeout) as response:
        return response.read()


def order(shop):
    """A customer buys something. Returns the receipt, or None if the order was not taken."""
    turn = next(_turn)
    item, pence = GOODS[turn % len(GOODS)]
    try:
        return json.loads(web(f"http://{shop}:8000/order", {"customer": NAMES[turn % len(NAMES)], "item": item, "pence": pence}))
    except OSError:
        return None


def point(shop, database):
    web(f"http://{shop}:8000/primary", {"database": database})


def uses(shop):
    return json.loads(web(f"http://{shop}:8000/status"))["database"]


def link(state):
    web(f"http://wan:9000/{state}")


def query(database, sql, *values, user="postgres", timeout=3):
    with psycopg.connect(host=database, dbname="shop", user=user, connect_timeout=timeout, autocommit=True) as connection:
        cursor = connection.execute(sql, values)
        return cursor.fetchall() if cursor.description else []


def takes_writes(database):
    """Whether an order from a shop server would still be stored there."""
    confirmed = threading.Event()

    def attempt():
        warnings = []
        try:
            with psycopg.connect(host=database, dbname="shop", user="shop", connect_timeout=2) as connection:
                connection.execute("INSERT INTO orders VALUES (-1, gen_random_uuid(), 'check', 'check', 0)")
                connection.rollback()
                connection.add_notice_handler(lambda notice: warnings.append(notice.message_primary))
                connection.execute("UPDATE last_number SET number = number")
            if not warnings:
                confirmed.set()
        except psycopg.Error:
            pass

    threading.Thread(target=attempt, daemon=True).start()
    return confirmed.wait(3)


def rebuild(database, how):
    done = CLUSTER / f"{database}.done"
    done.unlink(missing_ok=True)
    (CLUSTER / f"{database}.command").write_text(how)
    end = time.monotonic() + 90
    while not done.exists():
        if time.monotonic() > end:
            raise SystemExit(f"{database} did not come up: see `refault logs {database}`")
        time.sleep(0.3)


def both_sites_healthy(settings):
    """East is the main database, West follows it, and both shop servers write to East."""
    QUIET.touch()
    link("heal")
    rebuild("db-east", settings)
    rebuild("db-west", "standby")
    end = time.monotonic() + 30
    while not query("db-east", "SELECT 1 FROM pg_stat_replication WHERE state = 'streaming'"):
        if time.monotonic() > end:
            raise SystemExit("db-west is not following db-east: see `refault logs db-west`")
        time.sleep(0.3)
    for shop in SHOPS:
        point(shop, "db-east")
    RECEIPTS.write_text("")
    RECEIPTS.chmod(0o666)


@contextlib.contextmanager
def alone(wait=True):
    """Only one at a time may set the sites up or check them. Yields False if another has it."""
    with open(CLUSTER / "lock", "a") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX if wait else fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            yield False
            return
        yield True


def until(true, seconds):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        if true():
            return True
        time.sleep(0.5)
    return False


def switched():
    return not query("db-west", "SELECT pg_is_in_recovery()")[0][0]


def this_morning(by_the_service=False):
    """The state of both sites after last night.

    The first time, the failover service does the switching itself, so that its
    log tells the story. The checks do it by hand, because the service is yours
    to change.
    """
    both_sites_healthy("primary-as-it-was")
    for _ in range(10):
        for shop in SHOPS:
            order(shop)
    time.sleep(1)
    if by_the_service:
        QUIET.unlink(missing_ok=True)
        time.sleep(2)
    link("cut")
    for _ in range(4):
        order("shop-east")
    if not (by_the_service and until(switched, 20)):
        query("db-west", "SELECT pg_promote()")
    if not (by_the_service and until(lambda: uses("shop-west") == "db-west", 8)):
        point("shop-west", "db-west")
    for _ in range(5):
        order("shop-west")
    link("heal")
    for _ in range(3):
        order("shop-east")


def receipts():
    return [json.loads(line) for line in RECEIPTS.read_text().splitlines()]
