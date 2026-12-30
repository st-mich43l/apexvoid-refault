# Fixing the shop at night

The shop runs what the Git repository says. A change made only in the cluster is
put back within seconds.

1. If a commit can go out now, commit the fix. That is the whole job.
2. If it cannot wait: `sh emergency.sh start`, make the change, and write down
   what you changed.
3. Before you go to bed or hand over, commit the same change, then
   `sh emergency.sh end`. It refuses while the cluster and the repository differ.
4. While an emergency is open, nothing is being put back, including mistakes.
   Say in the team channel that it is open.
