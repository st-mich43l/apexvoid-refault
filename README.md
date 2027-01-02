<div align="center">

# 🔧 Refault

**Production failures, rebuilt as labs you run, fix and harden on your own machine.**

[![CI](https://github.com/st-mich43l/apexvoid-refault/actions/workflows/ci.yml/badge.svg)](https://github.com/st-mich43l/apexvoid-refault/actions/workflows/ci.yml)
[![Website](https://img.shields.io/badge/website-refaultlab.apexvoid.net-2ea44f?logo=googlechrome&logoColor=white)](https://refaultlab.apexvoid.net)
![Labs](https://img.shields.io/badge/labs-20-blue?logo=docker&logoColor=white)
![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&logoColor=white)
![Last commit](https://img.shields.io/github/last-commit/st-mich43l/apexvoid-refault?logo=git&logoColor=white)

![Tools used in the labs and the project](https://skillicons.dev/icons?i=go,py,nodejs,docker,kubernetes,postgres,kafka,terraform,react,ts,githubactions)

[🌐 Website](https://refaultlab.apexvoid.net) · [🚀 Quick start](#-quick-start) · [🧪 Labs](#-labs) · [🎤 Interview practice](#-practise-an-interview) · [🗺️ Roadmap](docs/ROADMAP.md) · [📝 Changelog](CHANGELOG.md)

</div>

## 🔍 How a lab works

Each lab rebuilds a failure from a public outage report, or a known failure described in official documentation, at an invented company. It starts a small broken system in Docker, and you work it in six steps:

1. 🔎 **Investigate.** Answer questions about what the running system shows.
2. 💭 **Predict.** Write the cause in your own words, before you see any options.
3. 🩺 **Diagnose.** Choose the cause. A wrong choice points to evidence against it.
4. 🛠️ **Fix.** Edit the real files. The checks replay the failure and test your fix.
5. 🛡️ **Prevent.** Choose the signal that would have caught it.
6. ⚖️ **Compare.** See your files beside a reference fix, with the reason for each change, and read the post-mortem behind the lab.

## 🚀 Quick start

📋 You need Docker with Compose, and Go 1.24 or newer. `refault list` shows how much memory each lab needs. CI runs the labs on Linux; Docker Desktop on macOS and Windows is untested.

```bash
go install github.com/st-mich43l/apexvoid-refault/cmd/refault@latest
refault ui
```

🖥️ **`refault ui`** opens Refault in your browser, served by the program on your own computer. Choose a lab, and its six steps run along the top: a terminal in the running system, your files, the logs and the checks sit beside one question at a time. A passed check shows your files beside the reference. It listens on `127.0.0.1` only, and no other website can reach it. `--no-open` prints the address instead, and Ctrl+C stops the server and leaves the lab running.

### ⌨️ Or with commands

The same lab, from your own terminal and editor. Both record the same progress.

```bash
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

🔑 A lab that needs a container with wide permissions says so in `refault list`, and `refault start` asks before the first start (`--yes` agrees in advance). Such a container is not privileged, but the difference is small: a program that set out to break out of it could probably take control of your computer. `refault stop` removes its containers and volumes, and `start` builds the lab again from your files. The labs marked 🔑 below need this.

Run `refault help` for the rest. Labs and progress live in `~/.refault`. Set `REFAULT_HOME` to change that.

Questions test what you understand, and checks test your fix. Passing one never counts as the other. A fix that differs from the reference and passes the checks is correct.

When the checks first pass, `refault list` records how: `solved`, `solved with hints` or `solved after seeing the answer`. This is your own progress, not proof of anything: the repository is public, and so are the answers.

## 🔎 Investigate in your browser

**Nothing to install:** every lab on [refaultlab.apexvoid.net](https://refaultlab.apexvoid.net/#labs) has an "Investigate now" button. You get the brief, the files, and the logs and command output of the real broken lab, recorded while it was failing. Answer the evidence questions, write down what you think is wrong, then name the cause. Afterwards you see the post-mortem and one way to repair it. Your answers stay in the browser's own storage.

This does not count as fixing a lab: nothing is repaired until you run it and its checks pass.

The evidence is listed in `labs/<id>/case.json` and saved in `recording.json`. Never edit a recording by hand. With Docker running, record it again after changing a lab:

```bash
python3 scripts/record-case.py backups-that-never-ran
```

## 🧩 Drills

A drill is a short exercise about one skill: 15 to 40 minutes, with no incident around it. In a code or testing drill what you write runs in a container on your own computer, with no network, and never in the `refault` program itself. An architecture drill runs nothing and needs no Docker.

| Kind | You get | You do | What decides |
| --- | --- | --- | --- |
| `code` | A small program, what it must do, and example tests | Write or repair the program | More tests, run against it |
| `testing` | A program that works, and what it does | Write its tests | They pass on correct versions and fail on broken ones |
| `architecture` | A system design with faults, its requirements and a budget | Correct the design | Fixed scenarios, such as losing a zone, on a model of it |

```bash
refault drill list                       # the drills and your results
refault drill start labels-lost-to-a-hiccup
refault drill check                      # marks what you wrote
```

| Command | What it does |
| --- | --- |
| `refault drill list [--kind <kind>] [--role <role>]` | Shows the drills |
| `refault drill start <drill>` | Writes the files to `~/.refault/drills/<drill>` and prints the task |
| `refault drill show [<drill>]` | An architecture drill: the design as it now is, and the changes you may make |
| `refault drill change <change> --because "…"` | An architecture drill: makes a change, with your sentence on what it gives up |
| `refault drill undo <change>` | An architecture drill: takes a change back, and those built on it |
| `refault drill rules` | The rules architecture drills are marked on |
| `refault drill check [<drill>]` | Marks what you wrote |
| `refault drill hint [<drill>]` | Shows the next hint |
| `refault drill solution [<drill>]` | Compares your files with one way to do it, and in a testing drill shows each broken version. In an architecture drill it sets an example design beside your changes. Before a pass it asks first and records it |
| `refault drill reset [<drill>]` | Back to the starting files |

Without a name, a command works on the last drill you started. `change` and `undo` always work on that one. Results are recorded as for labs, and a drill never touches the lab you are working on.

In a code drill a check says, for each case that fails, what went in, what was expected and what happened.

In a testing drill a check runs your tests on versions of the program that do what the description says, written differently, and then on versions with one fault each. A test that reaches into private details fails the first. For each fault your tests miss, it names the part of the description that the fault breaks, not the change.

An architecture drill is changed from the command line, not in files:

```bash
refault drill start orders-lost-with-a-data-centre
refault drill show
refault drill change database-copy --because "A second database to pay for and look after."
refault drill check                      # works out each scenario, step by step
```

Your sentence is kept and shown beside the example at the end. It is not marked. The design is worked out on a [simplified model](internal/drill/model/rules.json) with eight rules, each with a link to documentation; a real system has more to it.

The first `start` of each language builds its image, which needs the network once: about 70 MB for Python and 660 MB for Go. You do not need Python or Go for this. A check has no network, reads a copy of your source files only, and stops after 60 seconds or 1 MB of output. A testing drill's check takes about 8 seconds, because your tests run 11 times.

🖥️ **`refault ui`** has every drill too, under **Drills**: the task beside an editor for a code or testing drill, and the drawn design for an architecture drill. It is the same work as on the command line, so you can move between the two.

There are six drills so far, two of each kind; the code and testing ones are in Python and Go. The architecture drills are also [on the website](https://refaultlab.apexvoid.net/drills), with nothing to install. The website shows what a code or testing drill asks, and the command that starts it.

## 🎤 Practise an interview

**In your browser, with nothing to install:** [refaultlab.apexvoid.net/interview](https://refaultlab.apexvoid.net/interview) has the two rounds that need no running system, systems questions and design review, at the same levels and against the same clock. Your answers stay in the browser's own storage, and one button deletes them. The written examples appear after you have answered, and you rate yourself. The report can be copied or downloaded as Markdown. Troubleshooting, code change and incident story run on your computer:

```bash
refault interview --level mid --round troubleshooting
```

In a troubleshooting or code change interview you get a lab you have not passed, against a clock, under a neutral name: its title stays hidden until the report. It runs in its own workspace and Compose project, so your normal lab is not touched. All five rounds are written, for the labs marked 🎤 below:

| `--round` | Labs | Levels |
| --- | --- | --- |
| `troubleshooting` | The labs marked 🎤 | `entry`, `mid`, `senior`, `staff` |
| `code-change` | The labs marked 🎤 whose code is Python, Go or Node.js | `entry`, `mid`, `senior` |
| `design-review` | The labs marked 🎤 | `mid`, `senior`, `staff` |
| `systems` | None: five questions, one each on Linux, networks, databases, containers and observability | `entry`, `mid`, `senior`, `staff` |
| `incident-story` | One you have finished | `entry`, `mid`, `senior`, `staff` |

### 🧭 Prepare for a role

A role path is an ordered list of labs towards one kind of job.

```bash
refault list --role devops                    # the path, and how far you are
refault interview --role devops --level mid   # a round and a surprise lab from it
```

| `--role` | Path | Labs | Rounds that matter most |
| --- | --- | ---: | --- |
| `devops` | DevOps Engineer | 8 | troubleshooting, systems, incident story |
| `sre` | Site Reliability Engineer | 8 | troubleshooting, design review, incident story |
| `platform` | Platform Engineer | 8 | troubleshooting, design review, code change |
| `voice` | Voice/VoIP Engineer | 1 | troubleshooting, systems, incident story |
| `architect` | Solutions Architect | 5 | design review, systems, incident story |

Without `--round`, the interview takes the path's round you have practised least at that level and that has something to ask. An incident story waits until you have passed a lab of the path. The Voice path has too few labs to prepare anybody, and says so. [What each path covers, and what is missing](docs/roles.md).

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

## 🧪 Labs

20 labs on four tracks. 🟢 Entry · 🟡 Mid · 🔴 Senior · 🎤 has interview practice · 🔑 asks for wide permissions

### 🛠️ DevOps (11)

| Lab | Focus | Level | ⏱️ Time | 💾 Memory |
| --- | --- | --- | ---: | ---: |
| [Tills offline at midnight](labs/tills-offline-at-midnight/BRIEF.md) | 🐧 Servers and containers | 🟢 Entry | 25 min | 100 MB |
| [The new version never arrives](labs/new-version-never-arrives/BRIEF.md) 🎤 🔑 | ☸️ Kubernetes | 🟢 Entry | 30 min | 2000 MB |
| [Slower with every deploy](labs/worse-after-every-deploy/BRIEF.md) 🎤 | 🔁 Ansible | 🟢 Entry | 30 min | 600 MB |
| [Backups that never ran](labs/backups-that-never-ran/BRIEF.md) 🎤 | 🐧 Servers and containers | 🟡 Mid | 40 min | 100 MB |
| [The disk that filled itself](labs/disk-that-filled-itself/BRIEF.md) 🎤 | 🐧 Servers and containers | 🟡 Mid | 40 min | 200 MB |
| [A small tidy-up](labs/a-small-tidy-up/BRIEF.md) 🎤 | 🏗️ OpenTofu (Terraform) | 🟡 Mid | 40 min | 900 MB |
| [Down at every sale](labs/down-at-every-sale/BRIEF.md) 🎤 🔑 | ☸️ Kubernetes | 🟡 Mid | 45 min | 2000 MB |
| [The fix that came undone](labs/the-fix-that-came-undone/BRIEF.md) 🎤 🔑 | 🐙 Argo CD | 🟡 Mid | 45 min | 2000 MB |
| [The queue that never shrinks](labs/the-queue-that-never-shrinks/BRIEF.md) 🎤 | 📨 Kafka and Python | 🟡 Mid | 45 min | 1300 MB |
| [Cut off in mid-sentence](labs/cut-off-in-mid-sentence/BRIEF.md) 🎤 | ☎️ SIP | 🔴 Senior | 60 min | 200 MB |
| [Orders missing after the switch](labs/orders-missing-after-the-switch/BRIEF.md) 🎤 | 🐘 PostgreSQL | 🔴 Senior | 60 min | 300 MB |

### 🐍 Python (4)

| Lab | Level | ⏱️ Time | 💾 Memory |
| --- | --- | ---: | ---: |
| [Busy, scan again](labs/small-transactions-empty-pool/BRIEF.md) 🎤 | 🟡 Mid | 45 min | 400 MB |
| [The blip that would not end](labs/retries-that-made-it-worse/BRIEF.md) 🎤 | 🟡 Mid | 45 min | 300 MB |
| [The rollback made it worse](labs/the-rollback-made-it-worse/BRIEF.md) | 🔴 Senior | 50 min | 200 MB |
| [Everyone signed out](labs/everyone-signed-out/BRIEF.md) 🎤 | 🔴 Senior | 50 min | 200 MB |

### 🐹 Go (4)

| Lab | Level | ⏱️ Time | 💾 Memory |
| --- | --- | ---: | ---: |
| [Up and down every minute](labs/up-and-down-every-minute/BRIEF.md) | 🟡 Mid | 40 min | 200 MB |
| [Some lookups fail](labs/some-lookups-fail/BRIEF.md) | 🟡 Mid | 45 min | 200 MB |
| [Stuck at the dock](labs/config-file-that-doubled/BRIEF.md) 🎤 | 🟡 Mid | 45 min | 100 MB |
| [The address book went blank](labs/the-address-book-went-blank/BRIEF.md) | 🔴 Senior | 60 min | 200 MB |
### 🟩 Node.js (1)

| Lab | Focus | Level | ⏱️ Time | 💾 Memory |
| --- | --- | --- | ---: | ---: |
| [The same message, three times](labs/same-message-three-times/BRIEF.md) 🎤 | 🪝 Webhooks | 🟡 Mid | 45 min | 200 MB |

## 📦 Repository

| | |
| --- | --- |
| 🌐 **Website** | [refaultlab.apexvoid.net](https://refaultlab.apexvoid.net) |
| 💻 **Runner** | Go, with one library outside the standard library, for the WebSocket of `refault ui` |
| 🖥️ **Site** | React and TypeScript, built with Vite |
| 🐳 **Labs run on** | Docker with Compose, on your own machine: no cloud account |
| ✅ **CI** | [Tests, every lab verified broken and fixed, and the website](.github/workflows/ci.yml), also every night |
| 🚢 **Releases** | [Tags starting with `v`](.github/workflows/release.yml) build the runner for Linux, macOS and Windows |

| 📁 Path | Contents |
| --- | --- |
| `labs/` | One folder per lab |
| `drills/` | One folder per drill |
| `interviews/` | Interview material that is not about one lab, and the role paths |
| `jobs/` | The job boards and title rules of `refault-jobs`, the maintainer's [job ad collector](docs/jobs.md) |
| `cmd/`, `internal/` | The runner, in Go |
| `web/` | The website, and in `web/ui` the screens of `refault ui`, in React and TypeScript |
| `docs/` | [Roadmap](docs/ROADMAP.md), [role paths](docs/roles.md) and [job ads](docs/jobs.md) |
| `deploy/` | [How to deploy the website](deploy/README.md), and a Compose file for local preview |
| `deployment-template/` | The production Compose template, rendered by Ansible |

## ➕ Add a lab

```text
labs/<id>/
  lab.json        Title, checks, hints, questions and the reasons for the fix
  BRIEF.md        What people noticed, and what must be true at the end
  POSTMORTEM.md   The explanation, shown with the comparison
  workspace/      The broken system, with a compose.yaml
  checks/         Shell scripts that exit 1 with a clear message on failure
  probes/         Shell scripts that print one expected value from the running lab
  solution/       Files copied over workspace/ to fix it
  case.json       What the website shows of the running lab, and which question it answers
  recording.json  That evidence, written by scripts/record-case.py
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
