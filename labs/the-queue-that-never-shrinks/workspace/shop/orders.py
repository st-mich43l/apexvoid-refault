"""The shop: takes orders and puts each on the orders topic."""

import json
import time

from confluent_kafka import Producer
from confluent_kafka.admin import AdminClient, NewTopic

BOOTSTRAP = "kafka:9092"
admin = AdminClient({"bootstrap.servers": BOOTSTRAP})
if "orders" not in admin.list_topics(timeout=30).topics:
    admin.create_topics([NewTopic("orders", num_partitions=3, replication_factor=1)])["orders"].result()

producer = Producer({"bootstrap.servers": BOOTSTRAP})


def place(number):
    order = {"order": f"H-{number}", "to": f"customer{number % 900}@example.com"}
    producer.produce("orders", key=order["order"], value=json.dumps(order))
    producer.poll(0)


# This morning's orders, and then two more every second.
for number in range(1, 3001):
    place(number)
producer.flush()
print("3000 orders placed this morning", flush=True)
number = 3001
while True:
    place(number)
    number += 1
    time.sleep(0.5)
