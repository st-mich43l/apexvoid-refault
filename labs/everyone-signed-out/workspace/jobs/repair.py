"""Your repair of this morning's key store.

The checks run this once, with DATA_DIR set as for nightly.py. Run it
yourself with `python repair.py` in `refault shell`.
"""

import json
import os
import pathlib

DATA = pathlib.Path(os.environ.get("DATA_DIR", "/data"))
