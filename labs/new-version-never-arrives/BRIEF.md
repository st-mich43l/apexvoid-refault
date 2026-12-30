Bramblecote Seeds sells vegetable seeds online. The shop runs on a small Kubernetes cluster that it shares with other teams.

Version 2 of the shop, with a new planting calendar, was released this morning and announced to customers. Hours later the calendar is nowhere to be seen: **customers still get version 1**.

Get version 2 to them, and make sure a release can never be announced like that again.

## What you have

- `manifests/shop.yaml`: what the cluster is asked to run.
- `manifests/release.sh`: the release step. `sh release.sh FOLDER` applies the manifests in a folder.
- `manifests/PLATFORM.md`: the platform team's rules. They still apply when you finish.
- `refault shell` opens a shell in that folder, where `kubectl` works. `refault logs customers` shows what people visiting the shop get.

The `cluster` and `customers` folders build the cluster and play the visitors. There is nothing to fix in them.

## What must be true when you finish

- Every customer gets version 2.
- The platform team's rules are kept.
- `sh release.sh FOLDER` prints a line that starts with `Announced:` only when customers can get what is in that folder. When they cannot, it exits with an error.
- The cluster itself reports a release that is not getting through, within a minute, and customers are still served while it is stuck.

The checks apply your manifests with `release.sh`, try a release that cannot work, and ask the new version for its whole calendar. Keep the names `shop` for the Deployment and the Service.
