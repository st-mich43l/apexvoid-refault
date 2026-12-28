## What was broken

The service had 5 database connections, and each check-in used them badly in two ways.

1. **A transaction stayed open across the vendor call.** To number a wallet pass, the code inserted a row, then waited 400 ms for the signature before it committed. A connection belongs to its transaction from `BEGIN` to `COMMIT`, busy or not. That is why `pg_stat_activity` showed `idle in transaction`, and why the database looked quiet.
2. **Every question had its own transaction.** Each function in `store.py` opened and committed a session, and the party was read one ticket at a time. One check-in was a dozen transactions and more than 30 statements.

Five connections held for 0.4 seconds each can admit about 12 people a second. Everyone else waited one second for a connection and gave up. The same splitting let two doors admit one ticket, because one transaction read it and another marked it.

A bigger pool only moves the limit. Ten connections held that long still admit only 25 people a second.

## What happened at incident.io

incident.io described this in April 2023. Over about two weeks, their application had intermittent timeouts. A trace of one failed request showed that it had waited almost 20 seconds for a connection from the pool, while the database itself looked healthy.

No single query or endpoint stood out. After improving several queries and moving Slack event handling off the request path, they began to add up, for each kind of operation, the time it held a connection. Around then they found that Slack modal submissions were wrapped in a transaction that most of them did not need, which kept a connection for as long as it ran. Their conclusion was that many short transactions, added together, had caused the trouble. They removed that transaction, added explicit ones only where the code needed the guarantee, and had been free of these timeouts for four months when they wrote.

The post does not say what their handler did while it held the connection. The vendor call in this lab is ours. Read the [full post](https://incident.io/blog/database-performance).

## Take this to work

- A pool is spent in connection-seconds: how often you take a connection, times how long you keep it. Measure both, for each endpoint.
- Do not hold a transaction across anything that is not the database: an HTTP call, a queue, a file, a sleep.
- `idle in transaction` means a connection is being held and not used. `idle_in_transaction_session_timeout` puts a limit on it.
- Alert on pool saturation and on time spent waiting for a connection. Database CPU tells you about neither.
