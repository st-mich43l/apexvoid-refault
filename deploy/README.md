# Deploy the site

The website is static. Labs never run on the server.

## The path to production

1. A push to `main` that touches `web/`, `labs/`, `deployment-template/` or the
   workflow starts [Deploy web](../.github/workflows/deploy-web.yml). You can also
   start it by hand, on `main` only.
2. GitHub Actions runs the full CI, then builds `web/Dockerfile`, scans the image
   and pushes `mich43l/apexvoid-refault-web` to Docker Hub.
3. [`ansible-library`](https://github.com/st-mich43l/ansible-library) renders
   [`deployment-template/docker-compose.yml.j2`](../deployment-template/docker-compose.yml.j2)
   with the image digest, then pulls and starts the container on the server.
4. [`apexvoid-routing`](https://github.com/st-mich43l/apexvoid-routing) sends
   `refaultlab.apexvoid.net` to `apexvoid-refault-web:8080` over the Docker network
   `routing`. The container publishes no host port. The router owns ports 80 and 443
   and the TLS certificate.

## Before the first deploy

- This repository has the Actions secrets `DOCKERHUB_TOKEN` and `ANSIBLE_VAULT_PASSWORD`.
- `ansible-library` defines the `apexvoid-refault-web` project, and
  `ansible-library-ref` in the workflow names a commit that includes it.
- `apexvoid-routing` routes the hostname, and the certificate covers it.

## Check

```bash
curl -fsS https://refaultlab.apexvoid.net/healthz
```

On the server, `docker inspect -f '{{.State.Health.Status}}' apexvoid-refault-web`
should print `healthy`.

## Roll back

Redeploy an earlier commit in one of these ways:

- In the Actions tab, open the last good **Deploy web** run and choose
  **Re-run all jobs**. It rebuilds that commit with the `ansible-library` revision
  it was pinned to. GitHub allows this for 30 days.
- Revert the bad commit on `main` through a pull request. Merging it deploys again.

## Preview locally

```bash
docker compose -f deploy/compose.yaml up -d --build --wait
curl -fsS http://127.0.0.1:8088/healthz
docker compose -f deploy/compose.yaml down
```

Set `REFAULT_PORT` if port 8088 is taken.
