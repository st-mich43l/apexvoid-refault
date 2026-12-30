"""Watches the main database, and switches to the copy when it is lost.

It runs at the West site, so what is East it reaches over the link, through `wan`.
"""

import json
import pathlib
import time
import urllib.request

import psycopg

EAST = "host=wan port=5432 dbname=shop user=postgres connect_timeout=2"
WEST = "host=db-west dbname=shop user=postgres connect_timeout=2"
SHOPS = {"shop-east": "http://wan:8000", "shop-west": "http://shop-west:8000"}
LOST_AFTER = 3  # failed looks, one a second

QUIET = pathlib.Path("/cluster/quiet")  # present while the lab is being set up


def ask(database, sql):
    with psycopg.connect(database, autocommit=True) as connection:
        return connection.execute(sql).fetchone()[0]


def tell(url, database):
    """Tells a shop server which database takes the orders."""
    body = json.dumps({"database": database}).encode()
    urllib.request.urlopen(f"{url}/primary", body, timeout=2).close()


def main():
    failures = 0
    while True:
        time.sleep(1)
        if QUIET.exists():
            failures = 0
            continue
        try:
            still_a_copy = ask(WEST, "SELECT pg_is_in_recovery()")
        except psycopg.OperationalError:
            continue  # nothing to switch to
        if not still_a_copy:  # already switched
            continue
        try:
            ask(EAST, "SELECT 1")
            failures = 0
            continue
        except psycopg.OperationalError as error:
            failures += 1
            print(f"cannot reach the main database ({failures}): {str(error).splitlines()[0]}", flush=True)
        if failures < LOST_AFTER:
            continue
        try:
            ask(WEST, "SELECT pg_promote()")
        except psycopg.OperationalError:
            continue
        print("db-east is lost: db-west now takes the orders", flush=True)
        for shop, url in SHOPS.items():
            try:
                tell(url, "db-west")
                print(f"told {shop}", flush=True)
            except OSError as error:
                print(f"could not tell {shop}: {error}", flush=True)


if __name__ == "__main__":
    main()
