Saltmarsh Ferries shows departure times, with tide tables, from three servers. Every morning an Ansible deployment brings them up to date.

Each week the deployment has **taken a little longer** than the week before. This morning the service **would not start** on two of the three servers, and passengers there see nothing.

Find out why, get all three servers running, and make sure it cannot creep back.

## What you have

- `deploy/`: your files. `deploy.sh` runs `site.yml` against the servers in `inventory.ini`. `history.log` shows how long past deployments took.
- `refault logs control` shows this morning's deployment.
- `refault shell` opens a shell on the deployment machine, in `deploy/`, with `ansible` and `ssh web1` ready. Edit the files on your computer; inside the lab they are read-only.
- On each server, `timetablectl restart` starts the service and fails after 10 seconds. The service reads `/etc/timetable/timetable.conf`.

The `box` folder builds the servers. There is nothing to fix in it.

## What must be true when you finish

- `sh deploy.sh` succeeds, and every server answers with its tide tables.
- Run again straight away, it changes nothing.
- All three servers end up with the same settings.
- The address in `group_vars/all.yml`, `tides_url`, still decides where the tide tables come from, however many deployments follow.

The checks put the servers back to how they were this morning, then apply your deployment. So repairs made by hand on a server do not count.
