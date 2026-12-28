# Deploy the site

The site is static, so one small container behind the host's nginx is enough. Labs never run on this server.

## Before you start

- An A record for `refaultlab.apexvoid.net` points to the server.
- Docker with Compose, nginx, and certbot with its nginx plugin are installed.
- Ports 80 and 443 are open.

## First deploy

```bash
git clone https://github.com/st-mich43l/apexvoid-refault.git
cd apexvoid-refault
docker compose -f deploy/compose.yaml up -d --build
curl -fsS http://127.0.0.1:8088/healthz

sudo cp deploy/nginx-refaultlab.conf /etc/nginx/sites-available/refaultlab.apexvoid.net
sudo ln -s /etc/nginx/sites-available/refaultlab.apexvoid.net /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
sudo certbot --nginx -d refaultlab.apexvoid.net --redirect
```

If port 8088 is taken, set `REFAULT_PORT` when you run Compose and change `proxy_pass` to match.

## Update

```bash
git pull --ff-only
docker compose -f deploy/compose.yaml up -d --build
```

## Roll back

```bash
git checkout <last good tag or commit>
docker compose -f deploy/compose.yaml up -d --build
```
