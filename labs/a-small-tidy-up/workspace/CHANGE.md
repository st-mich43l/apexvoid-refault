# Please approve: tidy up the database configuration

From: Devi, on the platform team.

The database resources have grown names that say nothing (`app`, `library`). I moved them into a
`records` module, and called them `owner` and `loans`. It only renames things: same role, same
database, same settings.

`ops/today` in this folder is what runs now, and `infra` is what I propose.
