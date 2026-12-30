# Rules for anything that runs on this cluster

The cluster is shared, and it is small.

1. Say when you are ready, and take no traffic before that.
2. A release never leaves fewer copies serving than there were before it.
3. Every container has a memory limit, of 256Mi at most.
4. Images are on the cluster already. There is no registry to pull from.
