## What was broken

1. **The copy followed a little behind.** `db-east` confirmed an order as soon as it had stored it itself.
2. **The link dropped.** For a few moments `db-east` went on taking orders from the East shop, and none of them could reach the copy.
3. **The failover service did its job.** It could not reach `db-east`, so it made `db-west` the main database.
4. **It told the East shop once**, over the link that was down. Nobody tried again.
5. **Two databases took orders.** When the link came back, `db-east` was still writable and the East shop still used it. Each database held orders the other did not, and both had given out the same order numbers.

## Why the simple repairs fail

Pointing everything back at `db-east` loses every order taken in the West since the switch. Removing `db-east` loses every order only it has. Copying rows by order number overwrites or refuses, because both sides counted on. And copying before the old database stops taking orders leaves behind whatever arrives during the copy.

## The trade-off

A commit that waits for the copy (`synchronous_standby_names`) means that when the sites cannot hear each other, East cannot confirm an order, so it gives no receipt: fewer sales for a while, and nothing promised that can vanish. Not waiting keeps East selling, and accepts that a switch may leave confirmed orders behind, which then have to be found and merged. Neither is free, and which to pay is a business decision. Waiting also means that if only the copy fails, orders stop until it is back or somebody changes the setting.

A switch is also not finished when the new database is promoted. It is finished when everyone who writes has been told and the old database refuses writes. Until then the service has to keep trying.

## Where this comes from

The idea is taken from GitHub's [post-incident analysis of 21 October 2018](https://github.blog/news-insights/company-news/oct21-post-incident-analysis/): a 43-second loss of connectivity, an automatic switch of primary to the other coast, and writes on each side that the other did not have. **GitHub used MySQL.** This lab rebuilds the idea with PostgreSQL. The shop and everything in it are invented and far smaller.

## Take this to work

- Know which of your writes are confirmed before a second copy has them.
- Make order numbers, and anything else customers see, safe to merge, or keep a second identifier that is.
- After any failover, ask who still writes to the old primary, and prove the answer.
