Paperlane sells stationery online. Its orders live in one PostgreSQL database, and a small container backs that database up on a schedule.

Tomorrow morning the team moves the database to new hardware. The last item on the checklist is yours: **confirm we can restore from backup.**

It looks like a formality. The backup log says `completed` on every run, and the container is marked healthy. Nobody has ever restored one of these backups.

## What you have

- `db`: PostgreSQL 17 with about 500 customers and 20,000 orders
- `backup`: runs `backup.sh` every two minutes and writes to `/backups`

Your files are in the `backup` folder of your workspace. Script changes take effect on the next run. `refault check` rebuilds the image for you when the `Dockerfile` changes.

## What must be true when you finish

- `backup.sh` writes `orders-<timestamp>.dump` to `$BACKUP_DIR`, in `pg_dump` custom format.
- If a backup fails, `backup.sh` exits with an error and leaves no `.dump` file behind.
- `restore.sh <file> <database>` restores a fresh backup completely.
- `check_backup.sh` exits with an error when the newest backup in `$BACKUP_DIR` is missing, empty, unreadable, or older than `$MAX_AGE_MINUTES`.

Keep reading `BACKUP_DIR`, `MAX_AGE_MINUTES` and the `PG*` connection settings from the environment. The checks change them to replay the failure.
