Hollin Lettings keeps scanned tenancy documents on one small server. Its letting offices save and re-save them all day.

This morning the offices report that **saving a document fails: no space left on device**. The same thing happened last week. Someone emptied some space, saving worked again, and everyone moved on. The server still answers its health check, so nobody was warned either time.

Find out what is using the disk, get the offices saving again, and make sure it cannot come back without someone being told first.

## What you have

- `api`: saves documents to `/data`, the server's data disk. The disk is small on purpose: 16 MB.
- `cleanup`: frees storage blocks that no document uses any more, and records each one in `/data/journal/freed-blocks.log`. Billing reads that journal to stop charging for them. It runs on a schedule.
- `offices`: plays the letting offices. See `refault logs offices`.

Your files are in the `cleanup` folder of your workspace. Script changes take effect on the next run. `cleanup/store.sh` stands in for the storage provider's client, and `cleanup/unreferenced.txt` is the list of blocks to free. Neither is yours, so leave them as they are.

## What must be true when you finish

- The data disk is at least half free, documents saved earlier can still be read, and new ones can be saved.
- The cleanup job can run for a year without filling the disk, whatever the storage provider answers.
- Every block the provider is willing to free is freed, and the journal has a line `<time> <block> freed` for it. Nothing the provider did not free is recorded that way, and no record is ever lost.
- `check_disk.sh` exits with an error when less than `$MIN_FREE_PERCENT` of the disk that holds `$DATA_DIR` is free, and with success otherwise.

Keep reading `DATA_DIR`, `BLOCK_LIST`, `STORE_LIB` and `MIN_FREE_PERCENT` from the environment. The checks change them to replay the failure.
