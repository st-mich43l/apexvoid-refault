Harbourlight Cinemas shows free seats while people book. The `seats` service runs as builds on a platform, and a small release tool moves traffic from one build to the next.

A release of version v42 was going out this evening. Some seat requests began to fail. The team stopped it and rolled back, and **now every request fails**.

Get the shop working again, then find out why this happened and repair the tool.

## What you have

- `deploy`: the release tool, in Python. `refault shell` puts you beside it: try `python deploy.py status` and `python deploy.py builds`.
- `platform`: holds the builds and the routes, and serves the requests. It is not yours. It answers `GET /builds`, `GET /builds/<id>/ping`, and `GET` and `PUT /routes`.
- `visitors`: plays the people booking. See `refault logs visitors`.

Your files are the `deploy` and `live` folders of your workspace. `live/routes.json` says what share of the traffic each build gets. The platform reads it on every request, so **editing it by hand is the emergency way in**, and it always works. `live/deploy.log` is what the tool has done. There is nothing to fix in the `harness` folder, which the checks use.

## What must be true when you finish

- All live requests are answered by the build that served them before this release.
- `rollout VERSION` gives the new build 10% of the traffic and then all of it. It gives a build nothing before the build itself has shown it can serve. If no build of the version can, it changes nothing and exits with an error.
- `rollback` puts the routes back as they were before the last rollout, also after a rollout that was stopped halfway, and while `GET /builds` is down or mistaken.
- A good release still reaches 100%.

The tag on a build is whatever the person building chose. Keep reading `PLATFORM_URL`, `LIVE_DIR` and `STEP_SECONDS` from the environment, and keep the commands. The checks rely on them.
