Tidewater Photos makes a thumbnail of every upload. A service takes jobs from a
channel, and a few workers make the thumbnails. Every release hangs: the old
process does not stop until it is killed, and the thumbnails it was making are
lost. When an upload is broken, the service reports nothing useful.

## What `Process` must do

`Process(ctx, workers, jobs, handle)` in `pool.go` calls `handle` for the jobs
that arrive on `jobs`.

- At most `workers` calls run at once, and that many run when enough jobs wait.
  `workers` is at least 1.
- When `jobs` is closed and every call has ended, return nil.
- When a call returns an error, start no more calls, cancel the context that the
  running calls were given, and return that first error.
- When `ctx` is cancelled, start no more calls, and return `ctx.Err()`. This
  holds also while no job is waiting and `jobs` stays open.
- Never return while a call is still running, and leave no goroutine behind.
- Once it is stopping, a job that was taken from `jobs` and not started may be
  dropped.

## Try it

`pool_test.go` holds two example tests. With Go 1.25 or newer, run
`go test -race` in this folder. `refault drill check` runs them and more, with
the race detector. The tests use `testing/synctest`.
