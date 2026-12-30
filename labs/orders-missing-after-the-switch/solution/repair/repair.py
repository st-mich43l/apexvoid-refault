"""Your repair of this morning. 
The checks run it once, while customers are ordering through both shop servers.
Run it yourself with `python repair.py` in `refault shell`.
"""

import json
import time
import urllib.request

import psycopg

EAST = "host=db-east dbname=shop user=postgres"
WEST = "host=db-west dbname=shop user=postgres"
SHOPS = ("shop-east", "shop-west")


def point(shop, database):
    """Tells a shop server which database takes its orders: "db-east" or "db-west"."""
    body = json.dumps({"database": database}).encode()
    urllib.request.urlopen(f"http://{shop}:8000/primary", body, timeout=5).close()


# 1. Stop further damage: the old database takes no more orders.
with psycopg.connect(EAST, autocommit=True) as old:
    old.execute("ALTER SYSTEM SET default_transaction_read_only = on")
    old.execute("SELECT pg_reload_conf()")
    old.execute("SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE usename = 'shop'")
time.sleep(1)

# 2. One place for new orders.
for shop in SHOPS:
    point(shop, "db-west")

# 3. Copy what only the old database has. Both gave out order numbers after the
# break, so a copied order gets a new number. Its reference, which is on the
# customer's receipt, says which order it is.
with psycopg.connect(EAST) as old, psycopg.connect(WEST) as new:
    known = {row[0] for row in new.execute("SELECT reference FROM orders")}
    for reference, customer, item, pence, taken_at, number in old.execute(
        "SELECT reference, customer, item, pence, taken_at, number FROM orders ORDER BY number"
    ):
        if reference in known:
            continue
        now = new.execute("UPDATE last_number SET number = number + 1 RETURNING number").fetchone()[0]
        new.execute(
            "INSERT INTO orders (number, reference, customer, item, pence, taken_at) VALUES (%s, %s, %s, %s, %s, %s)",
            (now, reference, customer, item, pence, taken_at),
        )
        print(f"copied order {number} for {customer}: now number {now}")
