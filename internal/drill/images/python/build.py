"""Loads the learner's modules, so that a program that cannot run says only why."""

import importlib
import pathlib
import sys
import traceback

sys.path.insert(0, "/work")
files = sorted(p for p in pathlib.Path("/work").rglob("*.py") if not p.name.startswith("test_"))

for path in files:
    try:
        compile(path.read_bytes(), str(path.relative_to("/work")), "exec")
    except (SyntaxError, ValueError) as error:
        print("".join(traceback.format_exception_only(error)), end="")
        sys.exit(3)

for path in files:
    if path.parent != pathlib.Path("/work"):
        continue
    try:
        importlib.import_module(path.stem)
    except BaseException as error:  # Also SystemExit: loading must not end it.
        print(f"{path.name}: {type(error).__name__}: {error}")
        sys.exit(3)
