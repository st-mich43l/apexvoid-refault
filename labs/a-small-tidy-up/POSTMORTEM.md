## What was broken

1. **The addresses changed, and nothing said they were the same things.** OpenTofu looked for `module.records.postgresql_database.loans` in the state, found nothing, and planned to make it. It found `postgresql_database.library` in the state and no longer in the files, and planned to destroy it.
2. **The data is not in the files.** The new database would have had the same name and owner, and no loans.
3. **Nothing read the plan.** `apply.sh` approved whatever the plan said.

Undoing the rename keeps the data and gives up the change. Restoring a backup afterwards loses what was written since the backup, and the library is down in between.

## The trade-off in a guard

`prevent_destroy` is one line and stops a replacement, but it lives inside the resource block: a change that renames or removes the block takes the protection with it. A guard that reads the plan does not have that gap, and has to be told which types hold data. Neither helps a command typed past them, so changes should have one way to the server.

A `removed` block that keeps the object, with an `import` block for the new address, also works. So does `tofu state mv`, for one state only: every other copy of the system still plans to destroy.

## Where this comes from

This is a known failure, described in the Terraform documentation, not a report of a real outage. The library is invented. The documentation says that by default a new address is treated as an instruction to [destroy the existing resource and create a new one](https://developer.hashicorp.com/terraform/language/modules/develop/refactoring), and that a `moved` block renames without destroying. This lab uses OpenTofu, an open-source tool with the same language.

## Take this to work

- Read the plan, not the description of the change.
- "Destroy" in a plan for a rename means the tool has not understood that it is a rename.
- Guard stored data where the change is applied, not only where it is written.
