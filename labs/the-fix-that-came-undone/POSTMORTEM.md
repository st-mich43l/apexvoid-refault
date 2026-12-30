## What was broken

1. **The fix was beside the repository.** `kubectl set env` changed the Deployment. Git still held the retired address.
2. **Argo CD did what it was told.** With automated sync and self-healing on, a difference between cluster and repository is drift, and it was corrected, silently and within seconds. The engineer had already gone to bed.
3. **There was no other way to act.** Nothing said how to fix something that could not wait for a commit.

Making the same change in the cluster again would have been put back again. Turning automated sync off for good would have kept the fix and given up what keeps every other change honest.

## The trade-off in self-healing

It removes a whole kind of fault, the quiet hand-made change that nobody remembers, and it also removes the quiet hand-made fix. Teams that keep it on need a deliberate, visible way to pause it, and a way back that cannot lose work. The pause in this reference covers the whole application, so while it is open, mistakes stay too.

A [sync window](https://argo-cd.readthedocs.io/en/stable/user-guide/sync_windows/) that denies syncing for the emergency, removed after the same comparison, works too and leaves the application's own settings alone.

## "Synced" does not mean untouched

In this lab, a variable that somebody adds by hand, one the repository never mentions, stays where it is and the application still shows as synced. Argo CD compares what the repository sets. A change to that is drift; something extra beside it may not be. So `emergency.sh end` cannot promise that nothing was added, only that nothing the repository says was changed. Note what you did at night.

## Where this comes from

This is a known failure, described in the Argo CD documentation, not a report of a real outage. The museum is invented. The documentation describes how, with [self-healing](https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/) enabled, a change made to the live cluster is synchronised back to the state in Git.

## Take this to work

- With GitOps, a fix is not made until it is in Git.
- After any hand-made fix, ask what will put the old state back.
- Write the emergency route before the night you need it, and make it end loudly.
