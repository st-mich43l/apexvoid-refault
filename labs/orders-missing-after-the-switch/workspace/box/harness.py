"""What the checks do: put last night back, or break the link again, and count orders."""

import subprocess
import sys
import threading
import time

from market import DATABASES, QUIET, SHOPS, alone, both_sites_healthy, link, order, query, receipts, takes_writes, this_morning, uses


def stop(words):
    print(words)
    sys.exit(1)


class Customers:
    """Keeps ordering through both shop servers until the block ends."""

    def __enter__(self):
        self.log, self.over = [], threading.Event()
        self.threads = [threading.Thread(target=self.shop, args=(shop,)) for shop in SHOPS]
        for thread in self.threads:
            thread.start()
        return self

    def shop(self, shop):
        while not self.over.is_set():
            receipt = order(shop)
            self.log.append((time.monotonic(), shop, receipt))
            time.sleep(0.4)

    def __exit__(self, *exc):
        self.over.set()
        for thread in self.threads:
            thread.join()


def stored(database):
    return {str(row[0]): row[1:] for row in query(database, "SELECT reference, customer, item, pence FROM orders")}


def missing_from(database):
    held, promised = stored(database), receipts()
    lost = [r for r in promised if held.get(r["reference"]) != (r["customer"], r["item"], r["pence"])]
    if not lost:
        return []
    first = lost[0]
    return [f"{len(lost)} of {len(promised)} receipts are for an order that {database} does not have, "
            f"such as {first['customer']}'s {first['item']}, number {first['number']}."]


def repaired_morning():
    this_morning()
    with Customers():
        time.sleep(1)
        done = subprocess.run(["python", "/repair/repair.py"], capture_output=True, text=True, timeout=90)
        time.sleep(3)
    if done.returncode:
        stop("repair.py failed:\n" + "\n".join(done.stderr.strip().splitlines()[-4:]))


def the_database():
    used = {uses(shop) for shop in SHOPS}
    return used.pop() if len(used) == 1 else "db-west"


def received():
    repaired_morning()
    database = the_database()
    extra = set(stored(database)) - {r["reference"] for r in receipts()}
    wrong = missing_from(database)
    if extra:
        wrong.append(f"{database} holds {len(extra)} orders that no customer has a receipt for, such as doubled ones.")
    return wrong


def one_place():
    repaired_morning()
    wrong, used = [], set()
    for shop in SHOPS:
        placed = [order(shop) for _ in range(3)]
        if not all(placed):
            wrong.append(f"{shop}: a customer cannot order.")
        used |= {receipt["database"] for receipt in placed if receipt}
    if len(used) > 1:
        wrong.append("The two shop servers store their orders in different databases.")
    elif used:
        for database in set(DATABASES) - used:
            if takes_writes(database):
                wrong.append(f"{database} still accepts orders: anything with old settings would write there.")
    return wrong


def break_and_mend():
    both_sites_healthy("primary")
    QUIET.unlink(missing_ok=True)
    with Customers() as customers:
        time.sleep(4)
        link("cut")
        cut = time.monotonic()
        time.sleep(16)
        link("heal")
        time.sleep(10)
    if query("db-west", "SELECT pg_is_in_recovery()")[0][0]:
        stop("The failover service did not switch: db-west is still only a copy.")
    return customers, cut


def nothing_lost():
    customers, cut = break_and_mend()
    wrong = missing_from("db-west")
    if not any(shop == "shop-west" and receipt and at > cut + 9 for at, shop, receipt in customers.log):
        wrong.append("After the switch, customers at West cannot order.")
    return wrong


def both_back():
    break_and_mend()
    wrong = []
    for shop in SHOPS:
        receipt = order(shop)
        if not receipt:
            wrong.append(f"{shop}: a customer cannot order although the link is back.")
        elif receipt["database"] != "db-west":
            wrong.append(f"{shop} still stores orders in {receipt['database']}.")
    if takes_writes("db-east"):
        wrong.append("db-east still accepts orders after the switch.")
    return wrong


with alone():
    try:
        problems = {"received": received, "one-place": one_place, "nothing-lost": nothing_lost, "both-back": both_back}[sys.argv[1]]()
    finally:
        QUIET.unlink(missing_ok=True)
for problem in problems:
    print(problem[0].upper() + problem[1:])
sys.exit(1 if problems else 0)
