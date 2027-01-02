Parcelwise prints a shipping label for every order. To price one, the label
service asks a rate service that another team runs. Now and then that service
answers "try later" for a few seconds, and a label is lost each time. The last
attempt at a fix tried three times, waited a second between tries, and left the
warehouse queueing behind it.

## What `call` must do

`call(operation, *, budget, clock, sleep, uniform)` in `retry.py` runs
`operation` and returns its answer.

- `operation(timeout)` is given the number of seconds it may take, which is the
  time left of `budget`.
- When it raises `Unavailable`, try again, as often as the time allows. There is
  no limit on the number of attempts.
- Any other exception is not retried. It reaches the caller at once.
- Wait before each new attempt. The wait is random, anywhere from 0 up to a
  limit, so that many label printers that failed together do not come back
  together. The limit is 0.1 s before the second attempt, doubles before each
  one after that, and never passes 2 s.
- `budget` is the time in seconds for the whole of `call`: attempts and waits.
  If no time would be left after a wait, do not wait: raise the last
  `Unavailable` at once.

Tell the time only with `clock()`, wait only with `sleep(seconds)`, and draw
random numbers only with `uniform(low, high)`. The tests replace all three, so
that they run in no time and always give the same result.

## Try it

`test_retry.py` holds two example tests. With pytest installed, run `pytest` in
this folder. `refault drill check` runs them and more.
