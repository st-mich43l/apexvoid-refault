"""Sets the two sites up as they are this morning, then plays customers all day."""

import time

import psycopg

from market import DATABASES, QUIET, SHOPS, alone, order, query, this_morning


def set_up():
    try:
        return all(query(database, "SELECT 1 FROM orders LIMIT 1") for database in DATABASES)
    except psycopg.Error:
        return False


time.sleep(2)
while True:
    for shop in SHOPS:
        with alone(wait=False) as mine:
            if mine and not set_up():  # the first start, or new database containers
                this_morning(by_the_service=True)
                QUIET.unlink(missing_ok=True)
                print("customers are shopping", flush=True)
            elif mine:
                order(shop)
        time.sleep(4)
