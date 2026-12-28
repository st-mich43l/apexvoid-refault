"""Lab setup, not part of the server: it puts the disk in its starting state."""

from datetime import datetime, timedelta, timezone
from pathlib import Path

DOCUMENT = b"Tenancy agreement, scanned page.\n" * 250  # About 8 KB.


def prepare(documents: Path) -> None:
    documents.mkdir(parents=True, exist_ok=True)
    for number in range(1, 41):
        path = documents / f"tenancy-{number:03d}"
        if not path.exists():
            path.write_bytes(DOCUMENT)

    journal = documents.parent / "journal" / "freed-blocks.log"
    if journal.exists():
        return
    journal.parent.mkdir(exist_ok=True)
    start = datetime.now(timezone.utc) - timedelta(days=7)
    with journal.open("w") as out:
        for run in range(220):
            stamp = (start + timedelta(minutes=45 * run)).strftime("%Y-%m-%dT%H:%M:%SZ")
            out.write("".join(f"{stamp} blk-{block:05d} freed\n" for block in range(1, 1501)))
