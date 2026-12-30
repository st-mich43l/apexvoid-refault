## What was broken

1. **The allowance was version 1's.** Version 2 builds a planting calendar in memory when it starts, and needs about twice what its container was allowed.
2. **It never became ready.** Each new container reached the limit, was stopped, and was started again. The Deployment kept the old copies serving, as it was asked to.
3. **Nothing waited.** The release step announced as soon as the cluster accepted the files.

The old version carrying on is the rollout working. It is also why nobody noticed: nothing was down.

## The trade-off in a limit

Without a limit the new version would have arrived, and one large request could then take the memory of everything else on the node. A limit that is too low stops healthy work. Measure what a version needs, at start and under load, and set the request to what it normally holds. Raising the limit is the short answer; holding less in memory is often the better long one.

## Two ways to hear about it

Waiting in the release step tells the person who released. The progress deadline tells anything that watches the cluster, also when a release was made by hand. Neither rolls back: with a surge and no unavailable copies, a stuck release can wait for a person.

## Where this comes from

This is a known failure, described in the Kubernetes documentation, not a report of a real outage. The company is invented. A container that allocates more than its memory limit [becomes a candidate for termination](https://kubernetes.io/docs/tasks/configure-pod-container/assign-memory-resource/), and a Deployment that stops making progress [is marked as failed](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#failed-deployment) after its deadline.

## Take this to work

- A release is finished when customers have it, not when the command returns.
- "Still up" and "updated" are different. Watch for both.
- When a container keeps restarting, ask what ended it before changing anything.
