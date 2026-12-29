Fernway moves freight. Its programs find each other through an internal address book: each name, such as `api`, points at a plan, and the plan holds the addresses. A planner publishes new plans all the time, and two workers keep the address book on the newest one and clear old plans away.

A short while after things were started, **the address book went blank**: it has no address to give for `api`, the main service, or for the others. The workers are running, and they have not put it back.

Find out how it happened, and repair the workers so that it cannot happen again.

## What you have

- `applier-a` and `applier-b`: the two workers. They run the same Go program, which is yours.
- `store`: holds the plans and the records. It is not yours. What it offers is described at the top of `store/store.py`.
- `planner`: publishes plans.
- `clients`: plays the programs that look up addresses. See `refault logs clients`.

Your files are in the `applier` folder of your workspace. `refault check` rebuilds the program before it tests, and `refault start the-address-book-went-blank` rebuilds it for the live system. You do not need Go on your own machine. `harness.py` is used by the checks, and there is nothing in it to fix.

## What must be true when you finish

- A name is never moved from a newer plan back to an older one, however long any request takes, and a stalled worker does not stop the other.
- A plan that a name uses is never deleted. Old plans that nothing uses are still cleared away, so that only a handful are stored.
- A name is never pointed at a plan that has no address for it.
- A name that points at a plan which no longer exists is put right by the workers, without a person. The live address book recovers that way.
- Both workers keep running.

Keep reading `STORE_URL`, `WORKER` and `POLL_MS` from the environment, and keep sending your name in the `X-Worker` header. The checks rely on them.
