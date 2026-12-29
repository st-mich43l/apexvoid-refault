Linden Reads is an app for readers. Every book page shows how many people have that book on their shelf. The number comes from the counts service, which another team runs.

This afternoon the counts service failed over its database and answered nobody for a few seconds. Its team says it was back within ten seconds and has been healthy since. Yet **book pages still load slowly and show no counts**, and they are not getting better.

Find out how a few seconds became an outage, and make the pages service come through the next one.

## What you have

- `pages`: serves the book pages, in Python. This one is yours.
- `counts`: the other team's service. Read `refault logs counts`, and leave it as it is.
- `visitors`: plays the people reading. See `refault logs visitors`.

The failover happens once, about 20 seconds after the lab starts. To watch it again, run `refault stop` and then `refault start retries-that-made-it-worse`.

Your files are in the `pages` folder of your workspace. `refault check` rebuilds the service before it tests, and `refault start` rebuilds it for the live system. `harness.py` is used by the checks, and there is nothing in it to fix.

## What must be true when you finish

- A book page answers within 2 seconds, with its count or with `"readers": null`, whatever counts does.
- After counts has been unable to answer for a few seconds, the pages get their counts back by themselves.
- One page view costs counts at most 3 calls, and a single failed call does not lose the count.
- When a call for a page fails, the next one waits: about 100 ms or more, longer each time, and not the same for every page view.

Keep reading `COUNTS_URL` and `PORT` from the environment. The checks change them to replay the failure.
