## What was broken

1. **A failed run started again from the beginning.** The provider refused one block, `blk-01501`, every time. The job stopped there, the scheduler started it again, and it freed and recorded the first 1,500 blocks once more. It did this every second.
2. **The journal had no limit.** Each pass added another copy of the same 1,500 lines, until the file held almost the whole disk. The documents themselves took a small part of it.
3. **Nothing watched the disk.** The disk monitor was a placeholder, and the health check only asked whether the API process answered.

The blocks after `blk-01501` were never freed at all.

Deleting the journal, or making the disk bigger, moves the next failure to a later day. The job writes the same amount every run.

## What happened at Tarsnap

Tarsnap is an online backup service. In late June 2016 it began to see retried requests to Amazon S3 fail far more often than before. On July 16 a routine background job started, which marked unused blocks in S3 and logged each change to disk. Over the following week S3 writes failed again and again, the job aborted 142 times, and each time it restarted. By July 24 the log listed many blocks over a hundred times each and filled its filesystem. Other writes failed, and the service shut itself down. It was offline for 85 minutes. No customer data was lost.

Monitoring noticed that the service was down, not that the disk had been filling for a week. The fix that night was to delete the log, which the next run of the job would safely rebuild. In this lab billing depends on the journal, so it cannot simply be thrown away. That rule is ours.

Read Colin Percival's [full post-mortem](https://mail.tarsnap.com/tarsnap-announce/msg00035.html).

## Take this to work

- A job that retries by starting over must be safe to run twice: skip what is already done.
- One item that always fails must not stop the items behind it. Set it aside, report it, try it later.
- Alert on free space, early enough to act. A health check that only asks "are you running?" stays green while the disk fills.
- Look into strange failures while they are still harmless.
