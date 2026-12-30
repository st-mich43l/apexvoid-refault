Copperbeech Records sells vinyl from a small Kubernetes cluster. Every Friday it releases limited pressings, and **every Friday the site goes down**. The rest of the week it is fine.

The last drop was this morning. The team has already tried more copies of the shop, and it went down all the same.

## What you have

- `manifests/shop.yaml`: what the cluster is asked to run for the shop.
- `manifests/APP.md`: the addresses the shop answers.
- `refault logs customers` shows what visitors get. A drop comes every two minutes here, so you need not wait for Friday.
- `refault shell` opens a shell in `manifests/`, where `kubectl` works.

The shop asks the `warehouse` service how many copies of a record are left. Another team runs it, and it gets slow when it is asked a lot. You cannot change it. There is nothing to fix in the `cluster` folder.

## What must be true when you finish

- Through a drop, every page is answered.
- When the warehouse stops answering, the front page still is.
- A copy that hangs stops getting visitors within ten seconds and is restarted within a minute. The other copies are left alone.
- A new copy of the shop can be brought into service while the warehouse is stopped.

Keep the names `shop` for the Deployment and the Service. The checks slow the warehouse down, and make a copy hang.
