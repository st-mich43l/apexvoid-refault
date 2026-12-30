"""A shop server. It takes orders and prints a receipt for each one stored.

GET  /status                  which database it writes to
POST /order {customer, item, pence}
POST /primary {database}      "db-east" or "db-west"
"""

import json
import sys
import threading
import uuid
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import psycopg

SITE = sys.argv[1]
# Each shop server reaches its own site's database directly, and the other one over the link.
ADDRESSES = {
    "east": {"db-east": ("db-east", 5432), "db-west": ("wan", 5433)},
    "west": {"db-east": ("wan", 5432), "db-west": ("db-west", 5432)},
}[SITE]
current = "db-east"
RECEIPTS = threading.Lock()


def store(order, database, done, outcome):
    host, port = ADDRESSES[database]
    warnings = []
    try:
        with psycopg.connect(host=host, port=port, dbname="shop", user="shop", connect_timeout=2) as connection:
            connection.add_notice_handler(lambda notice: warnings.append(notice.message_primary))
            number = connection.execute("UPDATE last_number SET number = number + 1 RETURNING number").fetchone()[0]
            connection.execute(
                "INSERT INTO orders (number, reference, customer, item, pence) VALUES (%s, %s, %s, %s, %s)",
                (number, order["reference"], order["customer"], order["item"], order["pence"]),
            )
        if not warnings:
            outcome["number"] = number
    except psycopg.Error as error:
        outcome["error"] = str(error).splitlines()[0]
    finally:
        done.set()


class Handler(BaseHTTPRequestHandler):
    def reply(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        self.reply(200, {"database": current})

    def do_POST(self):
        global current
        wanted = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        if self.path == "/primary":
            current = wanted["database"]
            print(f"orders now go to {current}", flush=True)
            return self.reply(200, {"database": current})

        database = current
        order = dict(wanted, reference=str(uuid.uuid4()))
        done, outcome = threading.Event(), {}
        threading.Thread(target=store, args=(order, database, done, outcome), daemon=True).start()
        if not done.wait(3) or "number" not in outcome:
            print(f"order not taken ({database}): {outcome.get('error', 'the database did not confirm it')}", flush=True)
            return self.reply(503, {"error": "not taken"})
        receipt = dict(order, number=outcome["number"], shop=f"shop-{SITE}", database=database)
        with RECEIPTS, open("/receipts/receipts.jsonl", "a") as log:
            log.write(json.dumps(receipt) + "\n")
        print(f"order {outcome['number']} taken for {order['customer']} ({database})", flush=True)
        self.reply(200, receipt)

    def log_message(self, *args):
        pass


ThreadingHTTPServer(("0.0.0.0", 8000), Handler).serve_forever()
