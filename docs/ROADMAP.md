# Refault roadmap to 1.0

This is both the plan and the instructions for the coding agent.

## How to use it

Build one milestone per session. Tell the agent:

> Read `docs/ROADMAP.md`. Build Milestone N only, then stop.

| # | Milestone | Result | Release |
|---|---|---|---|
| 1 | Lab in the browser | `refault ui`: terminal, files, questions, checks and comparison on one screen | |
| 2 | Three more labs | Five labs across DevOps, Python and Go | |
| 3 | Easy install | Works without Go, on Linux, macOS and Windows | 0.2.0 |
| | **Stop: 10 people try it** | See "Test with people" | |
| 4 | Practice that lasts | Cold variants, learning paths, a kit for lab authors | 0.3.0 |
| 5 | Accounts and progress | Optional GitHub sign-in, progress sync, public profile | 0.4.0 |

## What exists today

- `internal/lab`: loads and validates labs. `internal/practice`: marking rules and progress. `internal/docker`: Compose. `internal/state`: `~/.refault/state.json`. `internal/diff`: file comparison. `internal/cli`: commands.
- Two labs, each with questions, probes, checks and a reference fix.
- `web/`: a static public site at `https://refaultlab.apexvoid.net`, deployed on every change to `main`.

If this section and the code disagree, trust the code and say so.

## Rules for every milestone

1. Work on a branch and open one pull request to `main`. Split it if it passes about 1,500 changed lines outside lab content and generated files. Do not merge, tag, release or deploy.
2. A learner's lab never runs on our servers.
3. Marking is deterministic. Rules live in `internal/practice` and nowhere else.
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

## Not planned yet

| Idea | Start only when |
|---|---|
| Hosted labs on our servers | People return for a second lab, and installing Docker is what stops the others. Needs a separate server with microVMs |
| Verified certificates | Hosted labs and private variants exist |
| Payments | At least 10 people ask to pay for something specific |
| Company interviews | A company agrees to a trial |
| AI tutor | Hints are measured and shown not to be enough |
