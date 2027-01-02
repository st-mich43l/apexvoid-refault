# Collecting job ads

`refault-jobs` is the maintainer's tool for finding out which skills employers ask for. It is a separate command. `refault` does not contain the code that downloads ads, and a test fails if it ever does.

```sh
go run ./cmd/refault-jobs fetch              # every board in jobs/boards.json
go run ./cmd/refault-jobs add --site linkedin # paste one ad, then Ctrl+D
go run ./cmd/refault-jobs list --role sre --region vietnam
go run ./cmd/refault-jobs remove <id>
go run ./cmd/refault-jobs prune --older-than 180d
```

Run it from the repository, which is where `fetch` looks for `jobs/boards.json`.

## Pasting a long ad

**A terminal cuts a long pasted line, and says nothing.** Linux keeps 4,095 bytes of a line, and macOS about 1,024 (not measured). The limit is in bytes, so a Vietnamese line is cut after far fewer letters. `add` saves nothing when a typed line reaches 4,094 bytes (1,022 on macOS). Give the ad as a file, or pipe it in:

```sh
go run ./cmd/refault-jobs add --site linkedin --file ad.txt
wl-paste | go run ./cmd/refault-jobs add --site linkedin --title "DevOps Engineer" --employer "Example Co" --location "Hanoi"
```

`wl-paste` is for Wayland; use `xclip -o` on X11, and `pbpaste` on macOS. With a pipe, the title, employer and location have to be options. Keep the file outside the repository, and delete it afterwards.

## Rules for the data

This repository is public, so:

- **Ad text never enters it.** Ads are kept in `~/.refault-jobs/`, which only you can read. `REFAULT_JOBS_HOME` moves the folder, but not into a repository.
- **Personal data is removed before saving**: email addresses, phone numbers and LinkedIn profile links are cut out. A sentence goes when it names a person: after a label such as "HR:" or "Hiring manager:", after a title such as "Ms.", or after words such as "please contact". So does a sentence that asks you to message the writer, and so do the names in the "hiring team" block that LinkedIn pastes. The rest of the line stays. A name with none of these around it cannot be detected, and stays in your local copy. Read what you paste.
- **Ad text is untrusted.** Nothing in it is followed, opened or run, and control characters are removed before anything is printed.

Only counts will ever be published, and no employer is ever named beside a question.

## Where ads come from

| Source | Address | Notes |
| --- | --- | --- |
| Greenhouse | `boards-api.greenhouse.io` | [Job Board API](https://developers.greenhouse.io/job-board.html) |
| Lever | `api.lever.co`, `api.eu.lever.co` | [Postings API](https://github.com/lever/postings-api) |
| LinkedIn, ITviec and any other site | none | You paste the ad with `add`. Nothing is requested from them |

Ashby has a public API too, and it is left out: `api.ashbyhq.com/robots.txt` answers 401.

`fetch` asks for one thing at a time, at most once a second for each host, and says who it is. It honours `Retry-After`, tries a 429 or a server error three more times, and follows no redirect to another host. A 401, a 403 or a CAPTCHA stops that source for the rest of the run: do not try to get round it. A request that takes more than 15 seconds fails its board, which the largest boards sometimes do. Run `fetch --board <name>` again.

## What is kept

For each ad: source, board, its id there, employer, title, locations with a region each, the date posted, first and last seen, the text, and a hash of the text. The same id is an update. The same text from one employer in several cities is listed as one ad.

`jobs/titles.json` says how a title becomes a role and a level, and how a place becomes `vietnam`, `asia-remote` or `other`. Titles that match none of the five roles are dropped, and `fetch` prints some of them so that mistakes show. A level comes from the title, then from the years of experience asked for, and is `unknown` when neither says.

`remove` and `prune` delete local copies. A fetched ad comes back while its board still lists it. `prune` counts from the day an ad was last seen.

## Adding a board

Find the employer's job page. A Greenhouse page is at `job-boards.greenhouse.io/<board>`, a Lever page at `jobs.lever.co/<board>` (`jobs.eu.lever.co` for `lever-eu`). Add it to `jobs/boards.json`, run `fetch --board <board>` once, and remove it again if there is no such board or no opening for any of the five roles.
