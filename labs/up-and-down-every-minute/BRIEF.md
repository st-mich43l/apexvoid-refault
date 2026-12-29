Tansy Table sells meal kits. One Go program serves the menu and order pages, and also turns each placed order into a receipt and a box label.

Since this morning **the whole app goes down about once a minute**. It comes back by itself, works for a while, and goes down again. Nothing has been deployed.

Find out why, keep the shop open, and make sure that no order is silently lost.

## What you have

- `app`: the shop's program, in Go. A small supervisor starts it again when it exits.
- `queue`: holds each placed order until the app says it has handled it. It is not yours.
- `shop`: plays the customers. See `refault logs shop`.

Your files are in the `app` folder of your workspace. `refault check` rebuilds the app before it tests, and `refault start up-and-down-every-minute` rebuilds it for the live system. You do not need Go on your own machine. `harness.py` is used by the checks, and there is nothing in it to fix.

## What must be true when you finish

- Nothing the app receives can take it down. `GET /menu` keeps answering.
- Good orders get the same receipt as they do now, at `GET /orders/<id>`. An order whose handling fails once or twice is tried again and gets its receipt.
- An order that keeps failing is moved to the queue `orders.failed`, with the body it arrived with, by its fifth delivery. No order disappears.
- `GET /health/messages` answers 200 with `{"set_aside": 0}` when nothing has been moved there, and 503 with the number when something has, also after a restart. The log names each order as it is moved.

Keep reading `LISTEN`, `QUEUE_URL` and `DATA_DIR` from the environment. The checks change them to replay the failure.
