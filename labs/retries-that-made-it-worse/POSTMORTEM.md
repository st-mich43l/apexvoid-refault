## What was broken

1. **Each page view called counts up to 10 times**, one straight after another. A second of silence was taken as a reason to ask again.
2. **A given-up call was not a cancelled call.** It stayed in the queue at counts, which answered it in turn, for nobody.
3. **The extra calls became the whole load.** The failover left a queue. Each view then timed out and called again, so 80 calls a second arrived at a service that answers 50. The queue stayed full, so every call waited too long, so every call was repeated.

The trigger was over in seconds. The outage kept itself going after it, with low CPU and no errors at counts.

More retries add to the load. A longer timeout lets calls succeed, and makes every reader wait for them. More workers at counts would hide it until the next, longer stall, and is another team's decision.

## What happened at Spotify

In 2013 Spotify described an incident with Popcount, the service that kept the subscribers of each playlist. Older code in the desktop client retried every request that timed out, with no backoff. The slower Popcount became, the more requests it received, until recovery was almost impossible. The developers made Popcount fail fast and return an empty list, and it began to make progress.

The client bug was not given a high enough priority. Some weeks later, more load on Popcount from a new feature, heavy logging and the same client behaviour took down much more. Cutting the affected servers off behind a firewall triggered the clients' backoff for lost connections, and that let the service recover.

Read the [full post](https://engineering.atspotify.com/2013/6/incident-management-at-spotify).

## Take this to work

- A retry is extra load, sent at the moment a service can least afford it. Limit how many, and wait longer each time.
- Add randomness to the wait, or callers that failed together return together.
- Set a timeout you can defend: how long would a person wait for this?
- Watch the ratio of calls to requests. It moves before anything else does.
