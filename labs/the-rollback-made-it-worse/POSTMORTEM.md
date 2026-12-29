## What was broken

1. **The filter was never applied.** The tool asked for builds with `env=production`. The platform reads `environment`, ignored the other without a word, and returned staging builds too.
2. **The first match won.** A release is built for staging first, so "the build of v42" was the staging one. It had no access to the production seat store: 401, on the tenth of requests it got.
3. **The rollback used the same lookup.** "The build of v41" was also the staging one, and it was given everything.

Editing the route ends the outage and leaves the tool as it was. Filtering on the tag trusts a label that staging can use too. Filtering on the environment alone trusts the list, which is what failed.

## The trade-off in a rollback

A rollback from a record needs no search and no healthy list. It also only knows what was serving before the last rollout, and will put back a build that has since become unsafe. That is why the manual route has to stay, and why the record is taken from what was really serving, not worked out from version numbers.

## What happened at Cloudflare

On October 30, 2023 several Cloudflare services were unavailable for 37 minutes. A deployment tool used by Workers KV returned production and staging builds together. During a progressive rollout it pointed part of production at the wrong build, which answered 401. A rollback was attempted through the same deployment API, and traffic then began to fail at scale.

Their ordinary ways of rolling back depended on Workers KV, through Cloudflare Access, so engineers edited the production routes by hand with a break-glass mechanism, back to the last known good build. Among the follow-ups they listed: the rollback should have access to a known good deployment identifier and work when Access is down, and deployments should be checked against the environment they are meant for.

Read the [full account](https://blog.cloudflare.com/cloudflare-incident-on-october-30-2023).

## Take this to work

- Restore service first, by the shortest safe route. Repair afterwards.
- Check what an API returned, not what you asked it for.
- Test the rollback, with the things it depends on switched off.
