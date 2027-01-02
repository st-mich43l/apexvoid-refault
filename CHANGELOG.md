# Changelog

All notable changes to this project are recorded here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Drills in `refault ui`. A code or testing drill has the task beside an editor,
  a check that saves first, shows that it runs and can be cancelled, and the
  comparison, with each broken version of a testing drill. An architecture drill
  has the website's screen. The browser and a terminal see the same files,
  design and result. The website shows a code or testing drill's task and the
  command that starts it.
- Architecture drills on the website, at `/drills`, with nothing to install. The
  design is drawn from its data and offered as tables too, what differs from
  the original is marked, and changes are made with check boxes. The rules of
  the model are on the page with their sources. An example design loads only
  after a pass or on request. Progress stays in the browser.
- Architecture drills, on the command line: a system design with faults, its
  requirements and a budget. `refault drill show`, `change`, `undo` and `rules`.
  A change comes with the learner's sentence on what it gives up, which is kept
  and not marked. A check works out each scenario on a simplified model of eight
  rules, each with a link to documentation, and explains it step by step. The
  first two: orders lost when a zone is lost, and a checkout that waits for a
  courier. No Docker is needed.
- Testing drills: the program is given and the learner writes the tests. They
  must pass on correct versions written differently and fail on versions with
  one fault each. A test that gives different results on the same code is
  reported, and a fault found only by a hang or a crash of the test file does
  not count. The first two: which backups a cleanup job deletes, in Python, and
  which version a release job picks, in Go.
- Drills: short exercises about one skill, marked by tests that run in a
  container on the learner's own computer, with no network. `refault drill list`,
  `start`, `check`, `hint`, `solution` and `reset`. A failed case says what went
  in, what was expected and what happened. The first two: retrying with a
  deadline, in Python, and a worker pool that stops cleanly, in Go. Progress is
  in `drills.json`, apart from the labs. `refault verify-drill` proves a drill,
  and CI runs it.
- `refault-jobs`, a maintainer's tool that collects job ads from public
  Greenhouse and Lever boards, or takes one that is pasted, and keeps them in
  `~/.refault-jobs/` with personal data removed. No ad is in the repository, and
  `refault` does not contain it. See `docs/jobs.md`.

### Changed

- `refault ui` has the case page's look: one header with its six steps, a list on
  the side for the brief, the terminal, the logs, the check results and your
  files, and questions one at a time. Logs wrap, with a button to turn that off.
  The list of labs is grouped by level, with a filter by track.
- Interview setup fits in one screen, and on a phone the button that starts stays
  in view. An interview in progress has one header of its own.
- A lab's page keeps the commands behind "Or work with commands".
- The site's header is 64 px high.
- The case page. One header shows the four steps and leads back to them, the
  page fills the window, and questions come one step and one at a time. Logs
  wrap, with their times in a column and the repeated container name left out;
  copying gives the recorded lines. A phone has a bar that turns between
  evidence and questions. The review is a view of its own.
- The home page. The headline has the full width, each of the five runs in the
  instrument is a button that shows what the job logged and the size of its file,
  and the labs are grouped by level, shortest first, with a count of those
  investigated. A filter by track is kept in the address, and the latest case
  you started is offered with its step.
- The install commands are on their own page, `/install`. The lab page, the end
  of a case and interview setup link to it.
- Controls, panels and selected rows on the website and in `refault ui`: a
  disabled button is a quiet outline, every control has a pressed state, and a
  selected row on graphite has a light edge instead of a white block.
- Two labs have the level "Mid" in place of "Junior to mid". A lab's level must
  be "Entry", "Mid" or "Senior".
- `case.json` takes `patience`, the seconds the recorder waits for an exhibit.
  The backup lab's recording now holds five runs.

### Fixed

- The focus ring on the Check button of `refault ui` could not be seen.

### Added

- `refault ui [--no-open]`: fix a lab in your browser, on your own computer. All
  labs with their progress, then the brief and the six steps beside terminals in
  the running system, the files, the logs and the checks, and a side-by-side
  comparison once the checks pass. The editor has line numbers, search and
  colours. Saving never overwrites a file that changed on disk, and leaving with
  unsaved edits asks first. It listens on `127.0.0.1` only, and no other website
  can reach it.
- Investigate a case on the website, at `/labs/<id>/investigate`, with nothing to
  install: recorded output, logs and files of the real broken lab, the evidence
  questions, a prediction, the cause, and then the repair and the post-mortem.
  All twenty labs have it. A case is "investigated", never "solved".
- `labs/<id>/case.json` and `scripts/record-case.py`, which record that evidence.
  The Cases workflow records it again and fails when it no longer answers the questions.
- Interview practice on the website, at `/interview`: systems questions and
  design reviews against a clock that can be paused and survives a reload, with
  the written examples after each answer and a Markdown report. Answers stay in
  the browser's own storage, and one button deletes them.
- `internal/interview/testdata/web.json`, shared cases that hold the website's
  rules to the command line's.
- `docs/design/`: the design reference for the website and `refault ui`.
- Roadmap milestones for the premium design and for interview practice at four levels.
- `docs/ROADMAP.md`: the milestones to 1.0, with the rules and acceptance criteria for each.
- Questions in both labs: two about evidence from the running system, one about the
  cause and one about the signal that would have caught it. Marking is
  deterministic and runs on your machine. Values read from your lab are saved by
  `refault start`, so rebuilding your fix does not change them.
- `refault questions` and `refault answer <id> <value>`, with `--reveal` to show
  an answer. The cause and prevention options stay locked until you save a
  prediction or pass the checks.
- `refault solution` compares your files with the reference fix, with a diff and
  the reason for each file. Before a pass it asks first; `--yes` skips the question.
- A recorded result when the checks first pass: `solved`, `solved with hints` or
  `solved after seeing the answer`. `refault list` shows it.
- `refault status` shows your progress through the six steps of a lab.
- `internal/practice`, the marking rules, apart from the command line.
- `refault verify-lab` also proves the probes, the marking and the reference diffs.
- A test that fails if a hint or an answer reaches the built website.

- Second lab, "Busy, scan again" (Python): a FastAPI and SQLAlchemy
  service that runs out of PostgreSQL connections when the theatre doors open, with
  four checks and a reference fix.
- `Deploy web` workflow: runs CI, builds and scans the website image, publishes it
  to Docker Hub and deploys it by digest to `refaultlab.apexvoid.net`.
- `deployment-template/`: the production Compose template for the website.
- OCI version, revision and creation labels on the website image.
- Third lab, "The disk that filled itself" (DevOps): a cleanup job that fills the
  server's 16 MB in-memory data disk until documents can no longer be saved, with
  four checks and a reference fix.
- Fourth lab, "Stuck at the dock" (Go): a bike-share gateway that panics on a
  generated file with every signal listed twice, with four checks and a reference fix.
- Fifth lab, "The blip that would not end" (Python): a few seconds of silence from
  one service turn into a lasting outage through the calls repeated at it, with four
  checks and a reference fix.
- A page, title, description and preview image for each lab, so that a shared link
  shows the lab.
- Shared tokens and components in `web/src/ui/`, for the website and `refault ui`.
- A CI test that opens every page at three widths and fails on sideways scrolling,
  a console error, a serious accessibility problem or a control that the keyboard
  cannot reach.
- Interview practice, the engine and the first material: `internal/interview` holds the
  rules for levels, rounds, the clock, hidden examples, ratings and reports, and
  `interview.json` holds a lab's questions. The first is the Mid troubleshooting round
  for "Backups that never ran". The commands and the screens are not part of this change.
- `refault interview`: practise a troubleshooting round from the command line, against
  a clock, on a lab whose name is hidden. It runs in its own workspace and Compose
  project and never touches your normal lab. `status`, `answer`, `next`, `check`,
  `shell`, `files`, `logs`, `hint`, `pause`, `resume`, `finish`, `list`, `report` and
  `delete`, and `--guide` for a friend who interviews you.
- Interview material for the troubleshooting round: all five labs at Entry, Mid, Senior
  and Staff. Entry requires fewer checks, and the interview says so.
- Two more interview rounds: code change (the Python and Go labs, Entry to Senior) and
  design review (all five labs, Mid to Staff), which runs nothing.
- The last two interview rounds: systems questions (40, each with its documentation)
  and incident story, about a lab you have finished.
- Sixth lab, "Tills offline at midnight" (DevOps, entry level): every till refuses
  head office at the same moment, with four checks and a reference fix.
- Seventh lab, "Up and down every minute" (Go, mid level): the whole shop goes
  down about once a minute, with four checks and a reference fix.
- Eighth lab, "Some lookups fail" (Go, mid level): some fare lookups start to
  fail while every fare server is up, with four checks and a reference fix.
- Ninth lab, "The rollback made it worse" (Python, senior level): a release fails
  and the rollback fails harder, with four checks and a reference fix.
- Tenth lab, "The address book went blank" (Go, senior level): two workers race
  and a record ends up with no addresses, with four checks and a reference fix.
- A Kubernetes cluster can run inside a lab: k3s in one container that is not privileged,
  with its images baked in and no way out to the internet. A proof lab that learners never
  see is run by CI on real Docker.
- Eleventh lab, "The new version never arrives" (Kubernetes, entry level): a release is
  announced while customers still get the old one, with four checks and a reference fix.
- Twelfth lab, "Down at every sale" (Kubernetes, mid level): a shop that is fine all week
  and collapses at every record drop, with four checks and a reference fix.
- Thirteenth lab, "A small tidy-up" (OpenTofu, mid level): a change that "only renames
  things" asks for approval, with four checks and a reference fix.
- Fourteenth lab, "The fix that came undone" (Argo CD, mid level): a fix made during the
  night is gone by morning, with four checks and a reference fix.
- Fifteenth lab, "The queue that never shrinks" (Kafka and Python, mid level): some
  customers get the same confirmation again and again while others get none, with four
  checks and a reference fix.
- Sixteenth lab, "Slower with every deploy" (Ansible, entry level): each morning's
  deployment takes longer until the service will not start, with four checks and a
  reference fix.
- Seventeenth lab, "Cut off in mid-sentence" (SIP with Kamailio and SIPp, senior level): calls
  through one phone company connect and then end by themselves, with four checks and a
  reference fix.
- Eighteenth lab, "Everyone signed out" (sign-in tokens in Python, senior level): people are
  signed out of several apps and signing in again helps only some of them, with four checks
  and a reference fix.
- Nineteenth lab, "Orders missing after the switch" (PostgreSQL, senior level): the database
  switched to its standby by itself, and some customers hold receipts for orders that do not
  exist, with four checks and a reference fix.
- Twentieth lab, "The same message, three times" (webhooks in Node.js, mid level): support
  agents get each customer message three times, sometimes in the wrong order, with four
  checks and a reference fix.
- A Node.js track on the website.
- Role paths for DevOps, site reliability, platform, voice and solutions architect work:
  `refault list --role <role>` shows the path and your progress, and `refault interview --role
  <role> --level <level>` chooses a round and a surprise lab from it. `docs/roles.md` says what
  each path covers and what is missing.
- Interview material for the ten newer labs: troubleshooting and design review for all of them,
  and code change for the three with application code.
- Every lab says how much memory it needs, in `refault list` and on the website.
- Before the first start of a lab that needs wide permissions, `refault start` and
  `refault interview` say what that means and ask.

### Changed

- The website and the README show `refault ui` as the first way to fix a lab,
  and the commands as the second.
- README: badges and icons, links to the website and documents, and the labs grouped
  by track with their level, time and memory.
- CI verifies the labs in three jobs at once, so that its time limit still holds as
  labs are added.
- "Busy, scan again": the service now answers "busy, please scan again", so that a
  surprise interview does not show the lab's title.
- `refault check` no longer prints the post-mortem. It names the cause and the
  prevention, so it now comes with `refault solution`.
- `refault reset` also clears answers, saved evidence and the recorded result.
- The website receives only the public fields of each lab, and its steps describe
  the new loop.

- The website is served behind `apexvoid-routing`, not an nginx installed on the host.
  `deploy/compose.yaml` is now for local preview and CI only.
- The website follows `docs/design/`: a new home page and lab pages.
- Titles and skills no longer give away the cause. "Small transactions, empty pool"
  is now "Busy, scan again", with the same id, and the skills of all five labs are
  reworded.
- For a lab with wide permissions, `refault stop` removes its containers and volumes.
  The learner's files are kept, and `start` builds the lab again from them.

### Removed

- `deploy/nginx-refaultlab.conf`, which would have conflicted with the central router.

### Security

- The website's JavaScript no longer contains the labs' hints. It was built from
  the whole of each `lab.json`.

- The website image upgrades its Alpine packages at build time, and moves nginx to
  1.30.9 or newer. The base image still ships 1.30.6, which has known HIGH and
  CRITICAL vulnerabilities. Its unused nginx modules are removed.

### Fixed

- On Windows, saving progress or an interview could fail with "Access is denied"
  when something else had the file open for a moment. It now waits and tries
  again.
- In `refault ui`, what you typed or pasted into a new terminal before it had
  connected was lost. It is now kept and sent.
- Two `refault` commands running at the same time no longer undo each other's
  progress: the state file is locked, and read again before each change.

- The deploy pins an `ansible-library` revision that defines `apexvoid-refault-web`.
- "The fix that came undone" keeps its Argo CD settings. The install was wiping
  them, so each repair of a change made by hand waited longer than the last, up to
  minutes, and a correct fix could fail its checks.

## [0.1.0] - 2026-12-28

### Added

- `refault` runner: start, investigate, predict, get hints, check, reset and stop labs with Docker Compose.
- First lab, "Backups that never ran", with four checks and a reference fix.
- Website with the lab catalogue and lab briefs, and deployment files for `refaultlab.apexvoid.net`.
- CI that proves each lab fails when broken and passes with the reference fix, every night and on every change.
- Release workflow that builds the runner for Linux, macOS and Windows.

[Unreleased]: https://github.com/st-mich43l/apexvoid-refault/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/st-mich43l/apexvoid-refault/releases/tag/v0.1.0
