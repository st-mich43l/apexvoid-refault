## What was broken

1. **A duration was measured with the time of day.** The service sent the time with each request as a number, and subtracted it from the time when the answer came back. The machine's clock was one second fast, and was set back while requests were in flight. Those requests seemed to take less than no time.
2. **The bad number was stored.** It went into the server's average, which was saved to disk.
3. **The crash came later, somewhere else.** Choosing a server calls `rand.Int63n` with a quarter of the average, and that panics below zero. The lookup stopped before the server was asked, so the average was never measured again. The clock was right, and lookups kept failing.

Restarting reads the same number back from disk. Catching the panic was already being done: the caller still gets an error.

## Why Go did not save us

Since Go 1.9, `time.Now` returns both the date and a reading of a monotonic clock, and subtracting two such values uses the monotonic one. That reading does not survive being turned into a number, being stored, or being sent somewhere. `ask` sent `UnixMilli()`, so only the date was left.

## What happened at Cloudflare

At midnight UTC on 1 January 2017 a leap second was applied. Cloudflare's DNS server, RRDNS, measured how quickly its upstream resolvers answered by subtracting two `time.Now()` values, which at that time could give a negative result. After several such measurements a smoothed value became negative, and a weighted choice of resolver passed it to `rand.Int63n`, which panicked. The panic was caught with `recover`, and some lookups for customers using CNAME records failed: about 0.2% of DNS queries at the peak. The fix stopped negative values being recorded, and the servers were restarted.

This lab differs in two ways. Cloudflare's code used `time.Now`, which has since gained its monotonic reading, so here the reading is lost by sending a number. And here the average is saved to disk, so a restart does not clear it.

Read the [full account](https://blog.cloudflare.com/how-and-why-the-leap-second-affected-cloudflare-dns/).

## Take this to work

- Use the date to say when something happened, and a monotonic clock to say how long it took.
- Check a value where it enters, not only where it first causes harm.
- A crash far from its cause usually means something stored a bad value. Find out what, and when.
