## What was broken

1. **A batch took longer than the sender was allowed to be away.** A Kafka consumer has to ask for more within `max.poll.interval.ms`. Each sender took up to 500 orders, which is 25 seconds of work, with a limit of 10.
2. **The work was done and never recorded.** The group took the sender out, so its commit failed. The partitions went back to the start of the same batch, and the same customers were written to again. Orders behind that batch never got a turn.
3. **Sending twice sent twice.** Nothing told the mail service that two requests were for the same confirmation.

More senders each take 500 orders and lose them the same way. Recording the batch before sending it stops the repeats, and then a sender that dies takes its unsent orders with it.

## The trade-off in the limit

A longer `max.poll.interval.ms` gives a batch more time, and gives a sender that has hung the same extra time before anyone else gets its orders. A batch of 500 on a slow day still records nothing for 100 seconds, and all of it is repeated if the sender stops. Smaller batches record more often, at the price of more commits. Another way is to pause the partitions and keep calling `poll` while the work is done elsewhere. That needs care of its own: partitions can be taken away and handed back while paused, and the pause has to be set again each time.

## Recording and sending cannot happen at once

Record first and a crash loses the message. Send first and a crash repeats it. Kafka cannot join an email to a commit, so the usual answer is to send first and make the repeat harmless, here with a key that the mail service remembers.

## Where this comes from

This is a known failure, described in the Apache Kafka documentation, not a report of a real outage. The tea shop is invented. The documentation says that a consumer which does not call `poll` within [`max.poll.interval.ms`](https://kafka.apache.org/documentation/#consumerconfigs_max.poll.interval.ms) is considered failed and its partitions are given to others. Red Hat has [an article](https://developers.redhat.com/articles/2023/12/01/how-avoid-rebalances-and-disconnections-kafka-consumers) about long processing and the rebalances it causes.

## Take this to work

- Watch how far a consumer group has got, not only whether its processes are up.
- Know how long your slowest batch takes, and keep it well inside the limit.
- Assume every message can be handled twice, and make that harmless.
