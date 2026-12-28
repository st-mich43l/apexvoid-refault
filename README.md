# Refault

Real production outages, rebuilt as labs you run, fix and harden on your own machine.

Each lab starts a small broken system in Docker. You investigate it, write down what you think is wrong, fix the real files, and run checks that replay the failure. Afterwards you compare your fix with the public post-mortem behind it.

## Quick start

You need Docker with Compose, and Go 1.24 or newer.

```bash
go install github.com/st-mich43l/apexvoid-refault/cmd/refault@latest
refault start backups-that-never-ran
```

| Command | What it does |
| --- | --- |
| `refault shell` | Opens a shell inside the lab |
| `refault predict "..."` | Records your theory and unlocks hints |
| `refault hint` | Shows the next hint |
| `refault check` | Replays the failure and tests your fix |
| `refault reset` | Returns the lab to its broken state |
| `refault stop` | Stops the lab and keeps your work |

Run `refault help` for the rest. Labs and progress live in `~/.refault`. Set `REFAULT_HOME` to change that.

## Labs

| Lab | Track | Time |
| --- | --- | --- |
| [Backups that never ran](labs/backups-that-never-ran/BRIEF.md) | DevOps | 40 min |
| [Small transactions, empty pool](labs/small-transactions-empty-pool/BRIEF.md) | Python | 45 min |

## Repository

| Path | Contents |
| --- | --- |
| `labs/` | One folder per lab |
| `cmd/`, `internal/` | The runner, in Go with no dependencies outside the standard library |
| `web/` | The website, in React and TypeScript |
| `deploy/` | [How to deploy the website](deploy/README.md), and a Compose file for local preview |
| `deployment-template/` | The production Compose template, rendered by Ansible |

## Add a lab

```text
labs/<id>/
  lab.json        Title, checks and hints
  BRIEF.md        What people noticed, and what must be true at the end
  POSTMORTEM.md   The explanation, shown after the checks pass
  workspace/      The broken system, with a compose.yaml
  checks/         Shell scripts that exit 1 with a clear message on failure
  solution/       Files copied over workspace/ to fix it
```

`refault verify-lab <id>` must pass before a lab is merged. It proves that every check fails on the broken system and passes with the reference fix. Checks test what the system does, never which commands were typed.

Tell the story in your own words with a fictional company, and link the original post-mortem. Record the change in [CHANGELOG.md](CHANGELOG.md).
