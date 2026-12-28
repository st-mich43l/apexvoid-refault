## What was broken

There were three separate faults, and each one hid the one before it.

1. **The client was older than the server.** The image installed PostgreSQL 15 tools, and the server runs 17. `pg_dump` refuses to dump a server with a newer major version, so every run failed.
2. **The script hid the failure.** Errors went to a file nobody read. The shell had already created the output file, so an empty `.dump` was left behind. The last command was an `echo`, so the script reported success.
3. **The monitor checked nothing.** The health check was a placeholder that always passed.

## What happened at GitLab

On January 31, 2017, a GitLab engineer meant to wipe a replica's data directory and ran the command on the primary instead. When the team turned to the daily `pg_dump` backups, there were none. The job had used PostgreSQL 9.2 tools against a 9.6 server. Failure emails had been sent, but the receiving server rejected them.

GitLab recovered from a disk snapshot that happened to be about six hours old. Copying it back took around 18 hours. Read the [full post-mortem](https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/).

## Take this to work

- A backup exists only after you have restored it. Schedule the restore, not just the dump.
- Alert when a good backup is **missing**. An alert sent by the failing job can fail with it.
- Write to a temporary name, verify, then rename.
- Upgrade database client tools in the same change as the server.
