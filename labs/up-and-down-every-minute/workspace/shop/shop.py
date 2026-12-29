"""Plays the customers: they place orders and look at the menu."""

import json
import time
import urllib.request

CUSTOMERS = ["Ines Duarte", "Kofi Mensah", "Marta Zielinska", "Deepak Rao", "Lena Hoff"]
DISHES = ["miso-ramen", "lemon-risotto", "black-bean-tacos", "green-curry"]


def call(url, body=None):
    data = None if body is None else json.dumps(body).encode()
    with urllib.request.urlopen(url, data=data, timeout=3) as response:
        return response.read()


def order(number):
    delivery = {"type": "home", "address": {"street": f"{number % 90 + 1} Mill Lane", "city": "Porto"}}
    if number == 1002:  # A present, to be collected from the shop counter.
        delivery = {"type": "collect"}
    return {
        "order": f"ord-{number}",
        "customer": CUSTOMERS[number % len(CUSTOMERS)],
        "items": [{"sku": DISHES[number % len(DISHES)], "qty": number % 3 + 1}],
        "delivery": delivery,
    }


number, last = 1000, 0.0
while True:
    if time.monotonic() - last >= 4:
        number, last = number + 1, time.monotonic()
        try:
            call("http://queue:8100/queues/orders/publish", {"id": f"ord-{number}", "body": order(number)})
        except OSError as error:
            print(f"could not place order: {error}", flush=True)
    try:
        call("http://app:8000/menu")
        print(f"{time.strftime('%H:%M:%S')} menu: ok", flush=True)
    except OSError as error:
        print(f"{time.strftime('%H:%M:%S')} menu: DOWN ({getattr(error, 'reason', error)})", flush=True)
    time.sleep(1)
