# Refault

Real production outages, rebuilt as labs you run, fix and harden on your own machine.

Each lab starts a small broken system in Docker. You work it in six steps:

1. **Investigate.** Answer questions about what the running system shows.
2. **Predict.** Write the cause in your own words, before you see any options.
3. **Diagnose.** Choose the cause. A wrong choice points to evidence against it.
4. **Fix.** Edit the real files. The checks replay the failure and test your fix.
5. **Prevent.** Choose the signal that would have caught it.
6. **Compare.** See your files beside a reference fix, with the reason for each change, and read the public post-mortem behind the lab.

## Quick start

You need Docker with Compose, and Go 1.24 or newer. `refault list` shows how much memory each lab needs.

```bash
go install github.com/st-mich43l/apexvoid-refault/cmd/refault@latest
refault start backups-that-never-ran
```

| Command | What it does |
| --- | --- |
| `refault shell` | Opens a shell inside the lab |
| `refault questions` | Lists the questions, which are answered and which are locked |
| `refault answer <id> <value>` | Marks one answer. Right: an explanation. Wrong: feedback, and you try again |
| `refault answer <id> --reveal` | Shows the answer and explanation, and records it |
| `refault predict "..."` | Records your theory, and unlocks hints and the cause and prevention options |
| `refault hint` | Shows the next hint |
| `refault check` | Replays the failure and tests your fix. It works at any time |
| `refault solution [--yes]` | Compares your files with the reference fix. Before a pass it asks first and records it |
| `refault status` | Shows your progress through the six steps, and the containers |
| `refault reset` | Returns the lab to its broken state and clears your answers |
| `refault stop` | Stops the lab and keeps your work |

A lab that needs a container with wide permissions says so in `refault list`, and `refault start` asks before the first start (`--yes` agrees in advance). Such a container is not privileged, but the difference is small: a program that set out to break out of it could probably take control of your computer. `refault stop` removes its containers and volumes, and `start` builds the lab again from your files. The Kubernetes labs need this.

Run `refault help` for the rest. Labs and progress live in `~/.refault`. Set `REFAULT_HOME` to change that.

Questions test what you understand, and checks test your fix. Passing one never counts as the other. A fix that differs from the reference and passes the checks is correct.

When the checks first pass, `refault list` records how: `solved`, `solved with hints` or `solved after seeing the answer`. This is your own progress, not proof of anything: the repository is public, and so are the answers.

## Practise an interview

```bash
refault interview --level mid --round troubleshooting
```

In a troubleshooting or code change interview you get a lab you have not passed, against a clock, under a neutral name: its title stays hidden until the report. It runs in its own workspace and Compose project, so your normal lab is not touched. All five rounds are written:

| `--round` | Labs | Levels |
| --- | --- | --- |
| `troubleshooting` | All five below | `entry`, `mid`, `senior`, `staff` |
| `code-change` | The Python and Go labs | `entry`, `mid`, `senior` |
| `design-review` | All five below | `mid`, `senior`, `staff` |
| `systems` | None: five questions, one each on Linux, networks, databases, containers and observability | `entry`, `mid`, `senior`, `staff` |
| `incident-story` | One you have finished | `entry`, `mid`, `senior`, `staff` |

Systems questions, design review and incident story run nothing and need no Docker. A systems question links the documentation behind it once you have answered. A design review gives you a system, numbers invented for the exercise and five questions. Its opening has to say what broke, so it gives away that lab's cause for a later troubleshooting interview.

| Command | What it does |
| --- | --- |
| `refault interview status` | Shows the time left, the current question and the last check |
| `refault interview answer` | Shows the question and takes your answer. End it with a line holding only `.` |
| `refault interview next` | Shows examples of a "Not yet", "Good" and "Strong" answer, takes your rating and goes on |
| `refault interview check` | Runs the checks that count at your level |
| `refault interview shell`, `files`, `logs` | Work inside the interview's lab |
| `refault interview hint` | Gives the next hint and records that you asked |
| `refault interview pause`, `resume` | Stops and starts the clock. `resume --no-clock` carries on after time is over |
| `refault interview finish` | Ends the interview |
| `refault interview report [number] [--markdown]` | Shows what the checks measured and how you rated your answers |
| `refault interview list`, `delete <number>` | Lists your interviews, or deletes one and everything in it |
| `refault interview --guide` | Writes a printable page, with the answers, for a friend who interviews you |

What the checks measure and how you rate your own answers are never added into one score, and nothing here says whether anybody would hire you. The lab is practice: if you tell its story in a real interview, say so.

## Labs

| Lab | Track | Time |
| --- | --- | --- |
| [Backups that never ran](labs/backups-that-never-ran/BRIEF.md) | DevOps | 40 min |
| [Busy, scan again](labs/small-transactions-empty-pool/BRIEF.md) | Python | 45 min |
| [The disk that filled itself](labs/disk-that-filled-itself/BRIEF.md) | DevOps | 40 min |
| [Stuck at the dock](labs/config-file-that-doubled/BRIEF.md) | Go | 45 min |
| [The blip that would not end](labs/retries-that-made-it-worse/BRIEF.md) | Python | 45 min |
| [Tills offline at midnight](labs/tills-offline-at-midnight/BRIEF.md) | DevOps | 25 min |
| [Up and down every minute](labs/up-and-down-every-minute/BRIEF.md) | Go | 40 min |
| [Some lookups fail](labs/some-lookups-fail/BRIEF.md) | Go | 45 min |
| [The rollback made it worse](labs/the-rollback-made-it-worse/BRIEF.md) | Python | 50 min |
| [The address book went blank](labs/the-address-book-went-blank/BRIEF.md) | Go | 60 min |
| [The new version never arrives](labs/new-version-never-arrives/BRIEF.md) | DevOps, Kubernetes | 30 min |
| [Down at every sale](labs/down-at-every-sale/BRIEF.md) | DevOps, Kubernetes | 45 min |
| [A small tidy-up](labs/a-small-tidy-up/BRIEF.md) | DevOps, OpenTofu (Terraform) | 40 min |
| [The fix that came undone](labs/the-fix-that-came-undone/BRIEF.md) | DevOps, Argo CD | 45 min |
| [The queue that never shrinks](labs/the-queue-that-never-shrinks/BRIEF.md) | DevOps, Kafka and Python | 45 min |

## Repository

| Path | Contents |
| --- | --- |
| `labs/` | One folder per lab |
| `interviews/` | Interview material that is not about one lab |
| `cmd/`, `internal/` | The runner, in Go with no dependencies outside the standard library |
| `web/` | The website, in React and TypeScript |
| `docs/` | [Roadmap](docs/ROADMAP.md) |
| `deploy/` | [How to deploy the website](deploy/README.md), and a Compose file for local preview |
| `deployment-template/` | The production Compose template, rendered by Ansible |

## Add a lab

```text
labs/<id>/
  lab.json        Title, checks, hints, questions and the reasons for the fix
  BRIEF.md        What people noticed, and what must be true at the end
  POSTMORTEM.md   The explanation, shown with the comparison
  workspace/      The broken system, with a compose.yaml
  checks/         Shell scripts that exit 1 with a clear message on failure
  probes/         Shell scripts that print one expected value from the running lab
  solution/       Files copied over workspace/ to fix it
  interview.json  Interview material, if the lab has it
```

`lab.json` holds the questions and one reason for each file in `solution/`:

```json
"questions": [
  {
    "id": "dump-size",
    "stage": "evidence",
    "prompt": "How many bytes is the newest file in /backups?",
    "type": "value",
    "probe": { "service": "backup", "script": "dump-size.sh" },
    "explanation": "..."
  },
  {
    "id": "cause",
    "stage": "cause",
    "prompt": "Why does every backup fail?",
    "type": "choice",
    "options": [
      { "id": "version", "text": "...", "correct": true },
      { "id": "password", "text": "...", "feedback": "..." },
      { "id": "disk", "text": "...", "feedback": "..." }
    ],
    "explanation": "..."
  }
],
"solution": [
  { "file": "backup/backup.sh", "why": "..." }
]
```

`lab.json` also states `memory`, in MB. A lab whose Compose file adds `privileged`, `cap_add`, `security_opt`, `devices`, a host namespace or the Docker socket must also say `"elevated": true`; its `memory` is then the sum of its `mem_limit` values, at most 2048.

The runner refuses to load a lab that breaks these rules:

- Two or three `evidence` questions, one `cause` and one `prevention`. The last two are choices.
- A `choice` has three to five options and exactly one correct one. Every wrong option has `feedback` that names evidence the learner can check, and never states the answer.
- A `value` has a `probe` or an `accept` list, not both. Use a probe when the value depends on the learner's system. It must print one line and exit 0, and it may have to wait for the evidence to appear.
- `solution` lists every file in `solution/` once, and nothing else.

Values are compared without regard to case or surrounding space, and as numbers when both are numbers. The website shows none of the hints, options, feedback, explanations or reasons.

The website needs a preview image for each lab. After adding a lab or changing a title or summary, run `npm run og` in `web/` (it needs Google Chrome) and commit the files in `web/public/og`. CI fails when one is missing or out of date.

`interview.json` holds, for each round (`troubleshooting`, `codeChange`, `designReview`) and each level it serves, what the interviewer says first, the checks that count and five questions, one each for investigation, cause, fix, prevention and communication. Every question has follow-ups and a written example of a "Not yet", "Good" and "Strong" answer. Only the Entry level may require fewer than all of the checks. A design review lists numbers to reason with instead of checks, and its questions look at scope, design, failure, trade-offs and rollout. A code change looks at reading, change, proof, risk and communication. A question marked `"needsReview": true` is never asked.

`internal/cli/testdata/cluster` is a small lab that proves a Kubernetes cluster runs in this format: k3s in one container with its images baked in, and no way out to the internet. CI runs it with `REFAULT_CLUSTER_TEST=1 go test -run Cluster ./internal/cli`. Start a Kubernetes lab from it.

`refault verify-lab <id>` must pass before a lab is merged. It proves that every probe works on the broken system, that every right answer is accepted and every wrong option refused with its feedback, that each listed file differs from the reference, and that every check fails on the broken system and passes with the reference fix. Checks test what the system does, never which commands were typed. Verify each question on the running lab, not from the solution.

Tell the story in your own words with a fictional company, and link the original post-mortem. Record the change in [CHANGELOG.md](CHANGELOG.md).
