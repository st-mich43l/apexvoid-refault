"""Your repair of this morning. It is empty.

The checks run it once, while customers are ordering through both shop servers.
Run it yourself with `python repair.py` in `refault shell`.
"""

import json
import urllib.request

import psycopg

EAST = "host=db-east dbname=shop user=postgres"
WEST = "host=db-west dbname=shop user=postgres"
SHOPS = ("shop-east", "shop-west")


def point(shop, database):
    """Tells a shop server which database takes its orders: "db-east" or "db-west"."""
    body = json.dumps({"database": database}).encode()
    urllib.request.urlopen(f"http://{shop}:8000/primary", body, timeout=5).close()
