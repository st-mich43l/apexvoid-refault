## What was broken

1. **The pattern did not match what the task wrote.** `lineinfile` looked for `^feed: `, and wrote `feed = ...`. Finding no match, it added a line.
2. **The line was new every time.** It carried the time of the run, so it never matched an existing line exactly either.
3. **The service did the work of every line.** Each one cost a moment at start, until the start passed its 10 second limit.

The servers differed only in how many deployments they had had. The newest one still started.

## Why the simple repairs fail

Tidying a file by hand mends one server until the next run. Skipping the task stops the growth and also stops the address ever changing, and leaves a new server without tide tables. Fixing the pattern alone replaces one of the old lines and keeps the rest.

## The trade-off in managing a file

Managing single lines leaves room for other hands in the same file, and every task has to be right about what it owns. A `template` owns the whole file: nothing can pile up in it, and anything added by hand is lost at the next run. Both are valid answers here.

## Where this comes from

This is a known failure, described in the Ansible documentation, not a report of a real outage. The ferry company is invented. The [`lineinfile` documentation](https://docs.ansible.com/ansible/latest/collections/ansible/builtin/lineinfile_module.html) says that the pattern should match both the line before and after it is replaced, to keep the task idempotent.

## Take this to work

- Run a playbook twice before trusting it. The second run should change nothing.
- A timestamp in a managed line makes every run a change.
- When servers that should be alike differ, ask what has happened to the older ones more often.
