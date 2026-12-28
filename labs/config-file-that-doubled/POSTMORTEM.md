## What was broken

1. **The publisher's query returned every signal twice** on the database nodes that had the permissions change. The file went from 120 signals to 240.
2. **The gateway trusted the file.** It had room for 200, and treated a file that did not fit as impossible: it panicked.
3. **Restarting could not help.** The new process read the same file and died the same way. Nothing kept a copy of the last one that worked.

Good and bad versions took turns, so the service recovered and failed again and again, which looks a lot like someone attacking it.

A higher limit would have let the doubled file in, to be caught by the next one that is bigger still. Swallowing the error would have left the gateway on old signals with nobody aware.

## What happened at Cloudflare

On November 18, 2025 a change to database permissions made a query return duplicate rows. The query built the "feature file" for Cloudflare's bot management, and the file more than doubled. The proxy that handles traffic had a limit of 200 features, well above the usual 60 or so, and code that did not handle going over it. It panicked, and requests failed with 5xx errors.

The file was rebuilt every five minutes, and only some database nodes had the change, so the network recovered and failed repeatedly. The team first suspected a large attack. Core traffic was largely flowing again after about three hours, once they stopped the bad file and put a known good one in its place. Among the follow-ups they listed was to check configuration files they generate themselves as strictly as input from users.

Read the [full post-mortem](https://blog.cloudflare.com/18-november-2025-outage/).

## Take this to work

- A file your own systems generate is still input. Check it before you use it.
- Keep the last version that worked, somewhere a restart can find it.
- Refusing a bad file is half the job. Say that you did, where an alert can see it.
- A limit you set long ago is part of the contract with whoever produces the data.
