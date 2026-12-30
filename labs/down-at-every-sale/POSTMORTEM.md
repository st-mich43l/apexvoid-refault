## What was broken

1. **The liveness probe asked about something else.** `/health` waits for the warehouse, and the probe gave it one second.
2. **A drop made the warehouse slow.** Containers that were working failed the probe and were restarted.
3. **Every copy asked the same warehouse.** They failed together. The copies that came back took all the visitors, asked the warehouse as much as before, and were restarted again, each time after a longer wait.

More copies did not help, because each new one waited for the same answer.

## The trade-off in a check

A check that looks deeper finds more, and can also punish a copy for a fault that is not its own. A restart mends what is broken inside one copy: a hang, a leak, a lost lock. It mends nothing in another team's service. Readiness can depend on more than liveness, but if every copy shares that dependency, all of them stop taking visitors at once, and the pages that did not need it go down too.

Removing the checks would have stopped the restarts, and left a hung copy hanging.

## Where this comes from

This is a known failure, described in the Kubernetes documentation, not a report of a real outage. The company is invented. The documentation warns that [a badly built liveness probe can lead to cascading failures](https://kubernetes.io/docs/concepts/workloads/pods/probes/): containers restarted under high load, failed requests, and more work for the pods that remain.

## Take this to work

- A liveness probe should ask only what a restart can change.
- Decide separately what takes a copy out of traffic and what restarts it.
- Rehearse the busy day with the slow dependency in it.
