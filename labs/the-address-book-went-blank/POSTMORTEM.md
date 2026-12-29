## What was broken

1. **The check was made once, early.** A worker asked whether its plan was newer than the one in use, then wrote the names one by one. When a request was delayed, the answer was several plans old by the time the write arrived, and it overwrote a newer plan with an older one.
2. **Cleanup went by age.** The other worker, having applied the newest plan, deleted the plans far behind it. One of them was the one just written back.
3. **Nothing could repair it.** Each worker began by reading the plan in use. It was gone, so both stopped there, every time.

A longer lock does not help: the check was outside it, and a lease can run out while its holder is stalled. A delay only moves the moment. One worker hides the race and leaves you nothing when it fails.

## The repair

The store can make a write conditional on the revision that was read. Then a late write is refused, whatever happened meanwhile. Cleanup removes only plans older than every plan in use, which cannot come back. A name is never given an empty plan, at the price that emptying one on purpose now needs a person.

## What happened at AWS

In October 2025, DynamoDB in US-EAST-1 became unreachable through its regional address. Its DNS was kept by a planner and by three independent enactors. One enactor, unusually delayed, applied a much older plan to the regional endpoint, over a newer one; its check that the plan was newer had been made at the start and was stale. At the same time another enactor, having applied the newest plan, ran a cleanup that deleted the old one. All addresses for the endpoint were removed, the state could not be updated by any enactor, and people had to correct it by hand.

AWS said it had disabled this automation worldwide, and before turning it on again would fix the race and add protections against applying wrong plans.

Read the [full account](https://aws.amazon.com/message/101925/).

## Take this to work

- A check is only as fresh as the moment it was made. Put the condition on the write.
- Delete what nothing can use, not what looks old.
- Automation should be able to start from a broken state.
