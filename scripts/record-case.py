#!/usr/bin/env python3
"""Records the evidence of a case from the real broken lab, and proves that it
answers the lab's questions. Needs Docker and Python 3.9 or newer.

    scripts/record-case.py backups-that-never-ran          writes labs/<id>/recording.json
    scripts/record-case.py --out /tmp/new LAB [LAB ...]    writes /tmp/new/<id>.json instead

labs/<id>/case.json lists what to record:
  files      files of the workspace that the case shows
  fromFiles  evidence questions that a file answers: {"question": {"file", "match"}}
  exhibits   what to look at, each with one of
               logs   a service, shown as `refault logs SERVICE`
               run    a command, run in `service` or else in the lab's own shell
             and, never shown to anybody:
               until   wait until the output matches this
               proves  {"question": "pattern"} the output must match, with
                       {value} for what the question's probe read

Never edit a recording by hand.
"""

import argparse
import json
import re
import shutil
import subprocess
import sys
import tempfile
import time
from datetime import datetime, timezone
from pathlib import Path

LABS = Path(__file__).resolve().parent.parent / "labs"
PATIENCE = 200  # seconds to wait for what an exhibit has to show
LINES = 200  # the most lines kept of one output, the last ones
ESCAPES = re.compile(r"\x1b\[[0-9;?]*[A-Za-z]|\r")


class Lab:
    def __init__(self, name):
        self.name, self.folder = name, LABS / name
        self.lab = json.loads((self.folder / "lab.json").read_text())
        self.case = json.loads((self.folder / "case.json").read_text())
        self.temporary = Path(tempfile.mkdtemp(prefix="refault-case-"))
        # Not named after the case: the name can show up in what is recorded.
        self.workspace = self.temporary / name
        shutil.copytree(self.folder / "workspace", self.workspace)

    def compose(self, *args, timeout=900):
        command = ["docker", "compose", "--project-name", f"refault-{self.name}", "--project-directory", str(self.workspace),
                   "--file", str(self.workspace / "compose.yaml"), *args]
        return subprocess.run(command, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, errors="replace", timeout=timeout)

    def execute(self, service, script):
        try:
            return self.compose("exec", "-T", service, "sh", "-c", script, timeout=180)
        except subprocess.TimeoutExpired:
            return subprocess.CompletedProcess([], 1, "the command did not finish")

    def probes(self):
        values = {}
        for question in self.lab["questions"]:
            if not question.get("probe"):
                continue
            script = (self.folder / "probes" / question["probe"]["script"]).read_text()
            for _ in range(5):
                done = self.execute(question["probe"]["service"], script)
                if done.returncode == 0:
                    break
                time.sleep(5)
            else:
                raise SystemExit(f"{self.name}: the probe for {question['id']} failed:\n{done.stdout}")
            values[question["id"]] = done.stdout.strip()
        return values

    def output(self, exhibit):
        if "logs" in exhibit:
            done = self.compose("logs", "--no-color", "--tail", str(exhibit["tail"]), exhibit["logs"])
        else:
            done = self.execute(exhibit.get("service", self.lab["shell"]), exhibit["run"])
        return ESCAPES.sub("", done.stdout).rstrip()

    def record(self, exhibit, values):
        patterns = [exhibit["until"]] if "until" in exhibit else []
        patterns += [proof.replace("{value}", re.escape(values.get(question, ""))) for question, proof in exhibit.get("proves", {}).items()]
        end = time.monotonic() + PATIENCE
        while True:
            text = self.output(exhibit)
            missing = [pattern for pattern in patterns if not re.search(pattern, text, re.M)]
            if not missing or time.monotonic() > end:
                return text, missing
            time.sleep(1)


def shorten(text):
    lines = text.split("\n")
    return "\n".join(lines[-LINES:]), max(0, len(lines) - LINES)


def record(name):
    lab, problems = Lab(name), []
    try:
        started = lab.compose("up", "--detach", "--build", "--remove-orphans")
        if started.returncode:
            raise SystemExit(f"{name} did not start:\n{started.stdout[-3000:]}")
        # Some labs finish setting the scene after they have started. A lab may well
        # stay unhealthy, so what this says does not matter.
        lab.compose("up", "--detach", "--wait", "--wait-timeout", "120")
        values, outputs = lab.probes(), {}
        for exhibit in lab.case["exhibits"]:
            text, missing = lab.record(exhibit, values)
            kept, left_out = shorten(text)
            outputs[exhibit["id"]] = {"output": kept, "leftOut": left_out}
            problems += [f"{name}: {exhibit['id']} never showed /{pattern}/" for pattern in missing]
            # What proves an answer has to be in the part that is kept.
            if not missing and left_out:
                for question, proof in exhibit.get("proves", {}).items():
                    if not re.search(proof.replace("{value}", re.escape(values.get(question, ""))), kept, re.M):
                        problems.append(f"{name}: {exhibit['id']} lost the answer to {question} when it was shortened")
        for question, proof in lab.case.get("fromFiles", {}).items():
            if not re.search(proof["match"], (lab.folder / "workspace" / proof["file"]).read_text(), re.M):
                problems.append(f"{name}: {proof['file']} does not answer {question}")
        recording = {"recordedAt": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%MZ"), "expected": values, "outputs": outputs}
        return recording, problems
    finally:
        lab.compose("down", "--volumes", "--remove-orphans", "--rmi", "local")
        shutil.rmtree(lab.temporary, ignore_errors=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("labs", nargs="+", metavar="LAB")
    parser.add_argument("--out", type=Path, help="a folder to write to instead of the lab's own")
    parser.add_argument("--print", action="store_true", help="print each recording too, for a CI log")
    args = parser.parse_args()
    failures = []
    for name in args.labs:
        print(f"== {name}", flush=True)
        try:
            recording, problems = record(name)
        except SystemExit as error:
            failures.append(str(error))
            print(error, flush=True)
            continue
        target = LABS / name / "recording.json"
        if args.out:
            args.out.mkdir(parents=True, exist_ok=True)
            target = args.out / f"{name}.json"
        text = json.dumps(recording, indent=2, ensure_ascii=False)
        target.write_text(text + "\n")
        if args.print:
            print(f"::group::recording of {name}\n{text}\n::endgroup::", flush=True)
        for problem in problems:
            print("  ", problem, flush=True)
        print("   recorded" if not problems else "   recorded, but it does not answer everything", flush=True)
        failures += problems
    if failures:
        sys.exit("\n".join(["", *failures]))


if __name__ == "__main__":
    main()
