Quarry Lane Library keeps its lending records in PostgreSQL, and sets the database up with OpenTofu, which reads and plans the same way Terraform does.

Devi, a colleague, asks you to approve a change. **"It only renames things."** Decide whether it is safe to apply. If it is not, make it safe and keep the new names.

## What you have

- `CHANGE.md`: what Devi wrote.
- `infra/`: the proposed files. `apply.sh` is how an approved change reaches a server.
- `ops/today/`: the files that describe what runs now.
- `refault shell` opens a shell in `infra/`, with `tofu` and `psql` ready: `tofu plan`, and `psql -h db -U postgres library`. Edit the files on your computer; inside the lab they are read-only.

## What must be true when you finish

- The new names stay: `module.records.postgresql_role.owner` and `module.records.postgresql_database.loans`.
- Applying the change keeps everything that is stored, in the same database, and leaves nothing more to apply.
- That holds wherever these files are applied, not only to the state in front of you.
- `sh apply.sh` still applies ordinary changes, and refuses a later change that would cost stored data.

The checks apply your files to a copy of today's system on a server of their own, so they never touch the one you are working on. If you apply something that loses data there, `refault reset` gives you a fresh library.
