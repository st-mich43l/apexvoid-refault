## What was broken

1. **One order had no delivery address.** It was to be collected from the shop, and the code that writes the box label expected an address. That is a nil pointer, and Go panics.
2. **The recover was in the wrong goroutine.** `consume` deferred a `recover`, but `Receive` runs every handler in a new goroutine. A panic there is nobody else's to catch, so the whole program exits, menu and all.
3. **The message came back.** It was never acknowledged, so the queue delivered it again to the restarted app.

Restarting faster only reaches the next crash sooner. Deleting the message gets the shop up until the next order like it.

Catching the panic is half the fix. A message that will never work still has to go somewhere a person will look.

## What happened at incident.io

On November 18, 2022 incident.io had 13 minutes of downtime over half an hour. One Go program ran their web, worker and scheduled jobs. A message on a Google Pub/Sub subscription made it panic, again and again.

Their event consumer did have a `recover`, but the Pub/Sub client's `Receive` starts new goroutines to run the handler, where that `recover` could not help. Heroku dropped part of the crash output, which listed about 300 goroutines, and that slowed the search. They ended the crashes by purging the suspect subscriptions, having treated those events as best effort. Afterwards they added a `recover` inside the handler, and split web and worker processes so that one could not take down the other.

Read the [full account](https://incident.io/blog/intermittent-downtime).

## Take this to work

- Every goroutine that runs your code needs its own `recover`, including the ones a library starts for you.
- Decide what happens to a message that keeps failing before you have one.
- Run background work apart from the pages people use.
