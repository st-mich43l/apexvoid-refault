"""Your repair of this morning's key store.

The checks run this once, with DATA_DIR set as for nightly.py. Run it
yourself with `python repair.py` in `refault shell`.
"""

import json
import os
import pathlib

DATA = pathlib.Path(os.environ.get("DATA_DIR", "/data"))


def read(name):
    return json.loads((DATA / name).read_text())


# Publish again every key that a token may still depend on. Its public half was
# saved in the history, so nothing new is made and nobody has to sign in again.
signing = set(read("signing.json").values())
issued = [json.loads(line) for line in (DATA / "issued.jsonl").read_text().splitlines()]
in_use = signing | {token["kid"] for token in issued}
published, history = read("published.json"), read("keys-history.json")
back = [key for key in history if key["kid"] in in_use]
for key in back:
    key.pop("removed", None)
    key.pop("removed_by", None)
    print(f"published again: {key['kid']}")
(DATA / "published.json").write_text(json.dumps(published + back, indent=2))
(DATA / "keys-history.json").write_text(json.dumps([key for key in history if key["kid"] not in in_use], indent=2))
