Marlow Market sells homewares from two sites, East and West. Each has a shop server and a database server. `db-east` is the main database, and `db-west` keeps a copy of it. A failover service makes the copy the main database if the main one is lost.

Earlier today the link between the sites dropped for a short while. The failover service switched to `db-west`, as it is designed to.

Now a few customers have a **receipt for an order that the shop cannot find**.

Put it right, and make sure that it cannot happen again without anybody knowing.

## What you have

- `repair/repair.py`: empty. Put your repair of today's state in it.
- `failover/agent.py`: the failover service. `db/east.conf` and `db/west.conf`: settings of the two databases. All are yours.
- `refault logs failover`, `shop-east`, `shop-west`, `db-east` and `db-west` show what each did.
- `refault shell` opens a shell in `repair/`. `psql -h db-east` and `psql -h db-west` reach the databases, and `/receipts/receipts.jsonl` holds every receipt that customers were given.
- A shop server answers `GET /status` with the database it writes to, and takes `POST /primary` with `{"database": "db-west"}`, as `repair.py` shows.
- A change takes effect when you run `refault check`, or `refault start orders-missing-after-the-switch` again.

The `box` folder builds the link, the shop servers and the customers. There is nothing to fix in it.

## What must be true when you finish

- Every order that a customer has a receipt for is in the database that the shop uses, once. The reference on the receipt says which order it is.
- Both shop servers store their orders in the same database, and the other one takes none.
- The next time the link drops and the service switches, no customer gets a receipt for an order that then goes missing, and customers at West can still order.
- When the link is back, customers at both sites can order.

Decide what the East shop does while it cannot hear West. The checks do not ask it to take orders then.

The sites on your computer run with today's original settings. Checks 3 and 4 build them again with yours, and then drop the link. Every check starts from a fresh state, so repairs made by hand do not count.
