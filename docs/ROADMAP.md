# Refault roadmap to 1.0

This is both the plan and the instructions for the coding agent.

## How to use it

Build one milestone per session. Tell the agent:

> Read `docs/ROADMAP.md`. Build Milestone N only, then stop.

| Order | # | Milestone | Result | Release |
|---|---|---|---|---|
| Done | 2 | Three more labs | Five labs across DevOps, Python and Go | |
| 1 | 6 | Premium design | The website follows `docs/design/` | |
| 2 | 1 | Lab in the browser | `refault ui`: terminal, files, questions, checks and comparison on one screen | |
| 3 | 7 | Interview practice | Five kinds of round at four levels | |
| 4 | 3 | Easy install | Works without Go, on Linux, macOS and Windows | 0.2.0 |
| | | **Stop: 10 people try it** | See "Test with people" | |
| 5 | 4 | Practice that lasts | Cold variants, learning paths, a kit for lab authors | 0.3.0 |
| 6 | 5 | Accounts and progress | Optional GitHub sign-in, progress sync, public profile | 0.4.0 |
| Beside these | 8 | Drills | Short exercises in code, testing and architecture | |

Milestone numbers never change. Follow the order column. Milestone 7 is the exception: its engine, commands and content are built first, and only its screens wait for Milestone 1.

## What exists today

- `internal/lab`: loads and validates labs. `internal/practice`: marking rules and progress. `internal/interview`: interview rules. `internal/docker`: Compose. `internal/runner`: what every interface does with a lab. `internal/state`: `~/.refault/state.json`, locked while it changes. `internal/diff`: file comparison. `internal/ui`: the local server of `refault ui` and its built screens, whose source is `web/ui`. `internal/cli`: commands.
- Twenty labs, each with questions, checks and a reference fix, and interview material for fifteen.
- `refault ui` (Milestone 1): every lab in the browser, served on the learner's own computer, with terminals, an editor, logs, checks and the comparison. Its screens are built from `web/ui` into `internal/ui/dist`, and CI fails when the two differ. Not yet tried with Docker on macOS or Windows.
- Interview practice on the command line (Milestone 7, part one) and role paths.
- `internal/drill`: drills, their files and how they are marked. `drills/<id>/` holds each one. `internal/drill/model` is the simplified model that architecture drills are worked out on, with its rules in `rules.json`. Two drills of each kind so far (Milestone 8, parts one to four). All are on the command line and in `refault ui`; the architecture ones run on the website too, from `web/src/drill/`.
- `cmd/refault-jobs`: the maintainer's collector of job ads, with its rules in `jobs/` and `internal/jobs/`. The learner's command does not contain it. It is the first step towards measuring which skills employers ask for; see `docs/jobs.md`.
- `web/`: a static public site at `https://refaultlab.apexvoid.net`, deployed on every change to `main`. It has interview practice for systems questions and design reviews, which run nothing, and every lab can be investigated there from evidence recorded in the running broken lab.

If this section and the code disagree, trust the code and say so.

## Rules for every milestone

1. Work on a branch and open one pull request to `main`. Split it if it passes about 1,500 changed lines outside lab content and generated files. Do not merge, tag, release or deploy.
2. A learner's lab never runs on our servers.
3. Marking is deterministic. `internal/practice` is the reference. The website has a small copy in `web/src/case/rules.ts`, and both are tested against `internal/practice/testdata/web.json`: change all three together.
4. Checks decide whether a fix is correct. Matching the reference is never required.
5. Existing `state.json` files and all current commands keep working.
6. Prefer the standard library. Every new dependency is pinned and justified in the PR.
7. Write interface text in plain English, in sentence case. Say what happened and what to do next.
8. Never invent facts about a real outage. Read the source, link it, and use a fictional company.
9. Update `CHANGELOG.md` under `[Unreleased]` in every PR (Keep a Changelog format), with one list per heading. Update `README.md` when behaviour changes.
10. Paste real output as proof: `gofmt -l .`, `go vet ./...`, `go test -race ./...`, the web build, and `refault verify-lab` for every lab. If you could not run something, say so.

---

## Milestone 1: the lab in the browser

`refault ui` starts a small web server on the learner's own machine and opens the lab in their browser. Docker still runs locally.

### Behaviour

- Without a lab, show all labs with their progress and a Start button. With an active lab, open it.
- Left: the brief and the six steps, with the current one open. Right: tabs for Terminal, Files and Logs. Always visible: Check and the last result.
- Show progress while Docker builds or checks run. Only one start, check, stop or reset runs at a time.
- Questions, prediction, hints, revealing and comparison follow `internal/practice` exactly.
- Comparison shows a side-by-side diff with the reason for each file.
- Reset and showing the solution early ask for confirmation, as on the command line.
- Warn before leaving with unsaved edits. If a file changed on disk since it was opened, say so instead of overwriting it.
- One column on narrow screens. Fully usable by keyboard. Never show status by colour alone.

### Design

- One Go binary with the built interface embedded. `go install` keeps working without Node: commit the built files, and add a CI step that rebuilds them and fails on any difference.
- Follow `docs/design/`. `interview-room.html` shows the layout for a running lab.
- Build it in `web/` as a second entry point that shares style and components with the public site. The public site must not contain it.
- Move logic that both the command line and the interface need out of `internal/cli` into a shared package. Do not copy it.
- Two processes can now change the state file. Add a lock and reload before each write, on all three systems.
- Terminal: xterm.js and a WebSocket. Open the shell through the Docker Engine API with a TTY, so the host needs no pseudo-terminal. Follow the learner's selected Docker context. Support resize, and end the shell when the tab closes.
- At most one library for WebSocket and one for connecting to Docker.

### Security

This server can open a shell and edit files. Any website the learner visits must be unable to reach it.

- Listen on `127.0.0.1` only, on a random free port, with no option to change the address.
- Create a random token at each start, pass it once in the opened URL, exchange it for an `HttpOnly`, `SameSite=Strict` cookie, and remove it from the address bar.
- Reject any request whose `Host` is not the exact local address and port.
- Require the correct `Origin` on every WebSocket and every request that changes something. Send no CORS headers.
- Set a strict Content-Security-Policy without inline scripts.
- The editor reaches only regular files inside the active workspace, through `os.Root`. Refuse links that lead outside, and limit file size.
- A terminal opens only services in the active lab's Compose project.

Write a test for each rule that proves the bad request is refused.

### Accept when

- A Playwright test in CI completes lab 1 in the browser, from evidence to comparison.
- The PR has screenshots of each step at 1360 px and 390 px, the binary size, and a list of platforms you did not test.

---

## Milestone 2: three more labs

One pull request per lab. Follow the format of the existing labs, with questions, probes, checks and reasons.

| Id | Track | Source to read first | Mechanism to rebuild |
|---|---|---|---|
| `disk-that-filled-itself` | devops | https://mail.tarsnap.com/tarsnap-announce/msg00035.html | A growing file fills the disk and takes the service down |
| `config-file-that-doubled` | go | https://blog.cloudflare.com/18-november-2025-outage/ | A generated file passes a built-in limit and crashes the process that loads it |
| `retries-that-made-it-worse` | python | https://labs.spotify.com/2013/06/04/incident-management-at-spotify/ | Clients retry a slow service until it cannot recover |

If a source cannot be opened, or describes a different mechanism, stop and tell me. Do not write its story from memory.

Each lab must refuse its tempting wrong fix. Test it and paste the output:

- Disk: a larger volume, or deleting files once by hand
- Config: only raising the limit, or ignoring the bad file with no alert
- Retries: more retries, a longer timeout, or more workers

Extra requirements:

- **Disk:** use a small size-limited `tmpfs`. It must be impossible to fill the learner's real disk.
- **Config:** the learner changes Go code. Keep the last good configuration, refuse the bad one, and make the refusal visible.
- **Retries:** the learner adds a time limit, backoff with jitter, and a retry limit. The checks prove that the service recovers after a short failure, and use no exact timings that would be unreliable on a slow computer.
- Each lab uses under 1 GB of memory and gives the same result five times in a row.

Remove each finished lab from `planned` on the website.

---

## Milestone 3: easy install, version 0.2.0

- `refault doctor`: checks Docker, Compose, the Docker connection, free disk space and memory, and says how to fix each problem.
- `install.sh` for Linux and macOS, and `install.ps1` for Windows. Download the release for the system, verify it against `checksums.txt`, install without administrator rights, and stop on any mismatch. Serve both from the public site.
- `refault version` says when a newer release exists. Check at most once a day, send nothing about the learner, fail silently offline, and allow turning it off.
- `refault feedback`: opens a GitHub issue filled with the version, system and lab name. It includes no answers, files or logs, and the learner sees it before sending.
- Test the full command-line flow in CI on Linux. On macOS and Windows runners, test everything that does not need Linux containers, and say what remains untested.
- Website: put the installer first and `go install` second. Show `refault ui` in the steps. Add a short page on what Refault stores and where.
- Website fix: the command blocks and the hero listing show horizontal scrollbars at ordinary desktop widths. Wrap or resize the text so they do not.
- Prepare the changelog for 0.2.0. The owner creates the tag.

**Owner decision needed first:** a license. Without one, nobody else may reuse or contribute to the code. If no `LICENSE` file exists, stop and ask.

---

## Test with people (before Milestone 4)

This is the owner's work, not the agent's.

- Ask 10 engineers to install Refault and do one lab while you watch. Do not help.
- Write down where each one stops, how long it takes, and whether they ask for another lab.
- Continue if at least 5 finish and ask for more. Otherwise fix what stopped them first.
- Replace the time estimate of each lab with the measured one.

---

## Milestone 4: practice that lasts, version 0.3.0

### Cold variants

- `refault retry <lab>` starts a different version of the same failure: another company, another symptom and another place in the code, with the same underlying cause.
- No hints, and no questions before the pass. The comparison stays available afterwards.
- Suggest it seven days after the first pass. Do not prevent an earlier try.
- Record the result separately as `solved cold`. This is the strongest result a lab can show.
- Store variants in `labs/<id>/variants/<name>/` with their own brief, workspace, checks and solution. `verify-lab` covers them.
- Write one variant for each of the first two labs. Use a separate Compose project name, so that a variant never touches the original.

### Learning paths

- A path is an ordered list of labs with one sentence on why the order matters. Store paths as data, and validate that every lab exists.
- Start with two: "First on-call shift" and "Backends that survive". Use only labs that exist.
- Show paths in `list`, in `refault ui` and on the website.

### Kit for lab authors

- `refault new-lab <id>` creates a complete skeleton with short comments. It fails `verify-lab` with clear messages until it is finished.
- `CONTRIBUTING.md`: how to choose an incident, write a brief without giving away the cause, test behaviour, and test the tempting wrong fix.
- Issue and pull request templates for new labs.

---

## Milestone 5: accounts and progress, version 0.4.0

Accounts are optional. Every lab works without one.

### Features

- Sign in on the website with GitHub.
- `refault login` shows a short code. The learner approves it on the website, and the command receives its own token. GitHub tokens never reach the command line.
- `refault sync` sends results. It runs only when the learner asks, or after they turn on automatic sync.
- A private dashboard: results, paths and suggested cold variants.
- A public profile, off by default, at `/u/<name>`. Label it "Self-reported from the learner's own machine". Never call it verified or a certificate.
- Export and delete all data from the settings page. Deletion takes effect at once.

### Data

Store the GitHub user id, username, lab id, result, dates and hint count. Never collect predictions, answers, files, logs or email. Publish this list on a privacy page.

### Service

- `api/`: FastAPI, SQLAlchemy and PostgreSQL, with migrations.
- Same origin: the site's nginx passes `/api/` to the service. The service and database are not on the public routing network.
- Store session and command tokens only as hashes, with expiry and a way to revoke them. Use `Secure`, `HttpOnly`, `SameSite` cookies, `state` in the sign-in flow, CSRF protection and rate limits.
- Validate every result against known lab ids. Repeated syncs must not create duplicates.
- The public site must keep working when the service or database is down.
- **Backups:** daily, with an automatic restore test and an alert when no recent good backup exists. This product teaches exactly that.

### Deployment

- Follow the `apexvoid-ledger` pattern in `ansible-library` for secrets and named services. Open a separate PR there, without touching other projects.
- The shared workflow may pass only one image digest. Check how it behaves with two images before choosing between digests and full commit tags.
- Set memory limits. The server also runs a live trading bot.
- Never handle secret values. List what the owner must create: a GitHub OAuth app and the vault entries.

### Accept when

- Tests cover sign-in, code approval, expiry, revoked tokens, one user trying to read another's data, export and deletion.
- A restore from backup is shown working in CI.

---

## Milestone 6: premium design

Bring the website to the standard in `docs/design/README.md`. Read that file and look at the pictures first.

- Build shared tokens and a small set of components: button, link, ruled list, panel, command block, table and field. `refault ui` will use the same ones.
- Rebuild the home page and the lab pages. Design the lab page yourself in the same language: brief on the left, actions on the right, spoilers closed.
- Do not show "Interview practice" on the website until Milestone 7 is merged. Leave out the matching home page section and links until then.
- Commands wrap or fit at every width. The page never shows a horizontal scrollbar.
- **Titles must not give away the cause.** "Small transactions, empty pool" and its skills list do. Change the text learners see before they start, and keep the lab id. Check the other four labs for the same problem.
- Add a page title, description and preview image for each lab, so that shared links look right.
- Keep the spoiler test, the Content-Security-Policy and the self-hosted fonts.

### Accept when

- The PR has pictures of every page at 1360, 768 and 390 px, beside the reference.
- An automated accessibility check reports no serious problems, and you have used every page by keyboard.
- Lighthouse scores at least 95 for performance and accessibility on the home page and one lab page. Paste the report.

---

## Milestone 7: interview practice for every level

A learner chooses a level and a round, works against a clock, and gets a report they can use to improve. The screens are in `docs/design/`.

Build it in two parts. The engine, the commands and the content come first and do not need Milestone 1. The screens come later, after Milestone 1. Do not work on either part while Milestone 1 is being built: both change `internal/`.

One part of the screens was built earlier, on the public website: systems questions and design review, which run nothing. Their rules are a TypeScript copy of `internal/interview`, held to it by `internal/interview/testdata/web.json`. Troubleshooting and code change still wait for Milestone 1.

### Levels

| Level | Who | What changes |
|---|---|---|
| Entry | First role, up to about two years | Evidence first, clear explanation, asking for help at the right moment |
| Mid | Owns services, joins on-call | Finds and fixes the cause, proves it, knows what the change could break |
| Senior | Leads incidents | Limits damage first, explains trade-offs, finds why nobody was warned |
| Staff | Sets direction across teams | Sees the pattern, chooses a standard and its cost, decides what not to fix |

Years are a guide, not a rule. Say so in the interface.

### Rounds

| Round | Minutes | Material |
|---|---|---|
| Troubleshooting | 45 | A lab, with a clock and follow-up questions |
| Code change | 45 | Read, change and prove code in a Python or Go lab |
| Systems questions | 30 | Linux, networks, databases and containers |
| Design review | 45 | Redesign a lab's system so that the outage cannot repeat |
| Incident story | 30 | Turn a finished lab into a two-minute answer |

The same outage serves every level. The questions, the required checks and the written examples change with the level.

### Design decisions (fixed)

- **Two kinds of result, never mixed.** Checks are measured. Spoken and written answers are rated by the learner, or by a friend, against written examples. No AI rating, no overall score, and no claim that somebody would be hired.
- **Written examples, not numbers.** Each question has a short example of "Not yet", "Good" and "Strong" for each level, describing things a listener could observe.
- Show the examples only after the learner has answered.
- **Surprise by default.** Choose a lab the learner has not passed. Its title, id, folder, containers and prompt must not give away the cause, so use a neutral name everywhere during an interview.
- An interview uses its own fresh workspace and Compose project. It never changes the learner's normal lab.
- Hints are allowed and recorded, as in a real interview where a candidate may ask.
- When time ends, offer to finish or to continue without the clock. Never delete work. Pausing is allowed and recorded.
- Never say or suggest that a question comes from a named company.

### Interviewer guide

A friend can run the interview. `refault interview --guide` creates one printable page for the chosen round: how to begin, the follow-up questions in order, when to help, the written examples and a rating sheet. It is marked as containing answers.

### Report

As in `interview-report.html`: what the checks measured, the rating for each skill, what to do to reach the next step, and an outline for telling the lab as a story. Remind learners to say that it was a practice lab. Never help them present it as a real job. Save reports locally, list earlier ones, and export to Markdown.

### Structure and commands

- Put the rules in a new `internal/interview` package, with no printing. The clock survives a closed terminal or browser.
- `refault interview --level mid --round troubleshooting`, plus `refault interview list` and `refault interview report`. `refault ui` offers the same through the screens.
- Lab material goes in `labs/<id>/interview.json`. Other rounds go in `interviews/`. Validate both when they load: every question has follow-ups, and three written examples for each level it serves.

### Content for the first version

- Troubleshooting for all five labs, at all four levels. Entry requires a named subset of the checks. Mid and above require all of them. Senior and Staff add follow-up questions, not extra trick failures.
- Code change for the Python and Go labs, at Entry, Mid and Senior.
- Design review for all five labs, at Mid, Senior and Staff.
- Systems questions: 40, with at least 8 for each level. Each has a reference to official documentation or a man page that supports the answer. Open every reference.
- Incident story for all levels.

Write the content in separate pull requests, one round at a time. The owner reviews every question before it is merged.

### Accept when

- `verify-lab` proves that each required set of checks fails on the broken system and passes with the reference fix.
- Tests cover the clock, pausing, a restart in the middle, a surprise lab when every lab is passed, and hidden examples.
- A test fails if a lab's real title, id or cause appears during a surprise interview.
- With the screens: a Playwright test completes one Mid troubleshooting interview, from setup to report.

---

## Milestone 8: drills

A drill is an exercise of 15 to 40 minutes about one skill. A lab is a whole incident; a drill is for writing code, writing tests or correcting a design, and nothing else.

| Kind | The learner gets | The learner does | What decides |
|---|---|---|---|
| `code` | A small program, what it must do, a few example tests | Writes or repairs the code | More tests, run against it |
| `testing` | Code that works, and its description | Writes the tests | They pass on correct versions and fail on broken ones |
| `architecture` | A design with faults, its requirements and a budget | Corrects the design | Fixed scenarios, run on a model of it |

### Rules

- The learner's code never runs on our servers, and never in the `refault` process. It runs in a container on their computer: no network, no capabilities, `no-new-privileges`, not root, read-only but for a small `/tmp`, with limits on memory, CPU, processes, time (60 seconds) and output (1 MB). Only a copy of their source files and the tests is mounted.
- Marking is deterministic. No AI, no score, and no claim about being hired.
- Matching the reference is never required. Each drill proves it with a second solution.
- A failed case says the input, what was expected and what happened. It does not print the reference or say how to fix it.
- A failure of Docker or of the image is never shown as a wrong answer.
- Hints, the reference and the result work as in labs. Progress is in `drills.json`, and a drill never changes the active lab.
- Fictional companies, our own tasks, and titles that give no answer away.

### Parts

1. The engine and code drills, on the command line. **Done.**
2. Testing drills. **Done.**
3. Architecture drills: first the model, its evaluator of at most ten rules and the commands (**done**), then the website (**done**), with a TypeScript copy of the evaluator tested against one shared file.
4. Code and testing drills in `refault ui`, with the architecture screens there too. **Done.**
5. Content: six drills of each kind, two Entry, two Mid and two Senior.

### A drill's folder

```text
drills/<id>/
  drill.json      Title, level, roles, hints, reasons, and what proves the drill
  TASK.md         What the program does or must do
  _files/start/   What the learner is given: the program and the tests

  A code drill adds:
  _files/checks/  The tests that run only in a check
  _files/solution/, second/, wrong/<name>/

  A testing drill adds:
  _files/correct/<name>/  The same program written differently
  _files/broken/<name>/   The program with one fault
  _files/solution/, second/, weak/   Sets of tests

  An architecture drill has no _files, and adds:
  design.json     The system, its requirements and budget, the allowed changes
                  and the scenarios
  solution.json   The example, a second design, wrong designs: not shown before
                  a pass or a request
```

The underscore keeps Go's tools away from the drill's code. `refault verify-drill <id>` proves, for a code drill, that the starting files fail, both solutions pass five times in a row, and each wrong one passes the examples and is refused by the case it names. For a testing drill it proves that the starting tests do not pass, that both full sets of tests pass every correct version and find every fault five times in a row, that the tests named in `drill.json` find each one, and that the weak set misses at least one.

A test finds a fault when it runs to its end and fails. A test that raises or panics counts; one that runs out of its 5 seconds, ends the test program or does not build does not.

For an architecture drill it proves that the design as given fails the scenarios stated, that the reference and a second, different design pass within the budget, that making every change costs more than the budget, that undoing any one change of the reference fails a scenario, and that each wrong design fails as stated.

### The model

A design is components (with the zone of each copy), connections, and the work that has to happen for each accepted request. A scenario asks three things: does the request work, is accepted work lost, is any done twice. Eight rules answer them; `internal/drill/model/rules.json` has them in plain English with their sources. Two more are allowed, and are kept for the drills about two writing regions and a leaked key. No rule names a drill. The model leaves out time to fail over or to add copies, and everything about how a real product behaves beyond its rule. Where that would teach something false, the drill or the rule changes.

The website has its own copy of the model, `web/src/drill/model.ts`. `internal/drill/testdata/web.json` holds a sum of what every set of changes of every design comes to, and both copies are tested against it. After a change to the model or a design, write it again with `go test ./internal/drill -run TheWebsiteModel -update`.

One source is an article and not product documentation: rule 4 cites the AWS Builders' Library on timeouts and retries. Documentation does not say that a managed database with a single standby keeps taking writes once the standby is lost, so no rule says it: with synchronous replication, writes wait when no second copy is left, and the first drill needs a third copy.

---

## Not planned yet

| Idea | Start only when |
|---|---|
| Hosted labs on our servers | People return for a second lab, and installing Docker is what stops the others. Needs a separate server with microVMs |
| Verified certificates | Hosted labs and private variants exist |
| Payments | At least 10 people ask to pay for something specific |
| Company interviews | A company agrees to a trial |
| AI tutor | Hints are measured and shown not to be enough |
