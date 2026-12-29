# jobscan

A small Go service that scans remote job boards every morning and sends a
deduplicated digest of **new** senior software-engineering roles to Telegram.

I built it to run my own 2026 job hunt on autopilot: instead of checking five
boards by hand, I get one ranked message with only the postings I haven't seen.

## What it does

- Fetches from several boards **concurrently** (one goroutine per source; a slow
  or failing board never blocks the rest), each behind a shared `context`
  deadline.
- Normalises every posting into one `Job` shape through a small `Source`
  interface, so adding a board is one file.
- Scores each role for a senior full-stack / platform / backend profile
  (seniority, stack keywords, remote, salary floor) and drops junk.
- Remembers what it has already reported in `data/seen.json`, so each run only
  surfaces what is new.
- Delivers the ranked digest to Telegram (reusing an existing user session).

## Sources

| Source | Transport |
|---|---|
| RemoteOK | JSON API |
| Remotive | JSON API |
| We Work Remotely (full-stack / back-end / devops) | RSS (XML) |

Boards that block automated access (ITViec, TopDev) are out of scope; those are
checked by hand.

## Layout

```
main.go      orchestration: concurrent fetch, dedupe, rank, render
job.go       Job model, Source interface, the seen-store
sources.go   one fetcher per board
filter.go    scoring, salary parsing, the knobs to tune the hunt
run.sh       build → run → send to Telegram
send.py      stdin → Telegram Saved Messages (chunked)
```

## Run

```sh
go build -o data/jobscan . && ./data/jobscan     # prints the digest
./run.sh                                         # build, run, send to Telegram
```

Tune the target in `filter.go` (`minScore`, `salaryFloorYr`, `maxReport`,
and the keyword lists). Scheduled daily via launchd (`com.jobscan.daily`).

Standard library only — no external dependencies.
