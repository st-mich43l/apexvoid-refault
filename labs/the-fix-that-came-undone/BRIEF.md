Wrenfield Museum sells timed tickets online. The shop runs on Kubernetes, and the team ships it through a Git repository that Argo CD watches.

Last night nobody could buy a ticket: the payment provider had retired an address. The on-call engineer fixed it at 02:14 and saw tickets selling again. **This morning the fault is back, and nobody has touched anything.**

Get tickets selling in a way that lasts, and give the team a safe way to act the next time something cannot wait.

## What you have

- `team/night.log`: the engineer's notes.
- `team/gitops/`: the files of the Git repository. `sh publish.sh "message"` commits them, as merging a pull request would.
- `team/app.yaml`: what Argo CD is told to do.
- `team/emergency.sh` and `team/RUNBOOK.md`: the emergency route, not written yet.
- `refault shell` opens a shell in `team/`, where `kubectl` works. `refault logs visitors` shows what buyers get. Edit the files on your computer.

The `cluster` folder builds the cluster, the Git server and the payment provider. There is nothing to fix in it.

## What must be true when you finish

- The shop takes payments, also if it has to be rebuilt from the repository alone.
- Outside an emergency, the repository stays in charge of everything it says.
- After `sh emergency.sh start`, a change made by hand stays.
- `sh emergency.sh end` puts the repository in charge again. It refuses, and changes nothing, while the cluster holds a change that the repository does not.

The checks commit what is in `gitops/`. Say in `RUNBOOK.md` when to use the route; nothing checks your words.
