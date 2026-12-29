#!/usr/bin/env bash
# Morning job scan: fetch → filter → dedupe → Telegram digest.
# Scheduled by launchd (com.jobscan.daily). Safe to run by hand any time.
set -euo pipefail
cd "$(dirname "$0")"

TG="$HOME/.local/share/claude-giao/tg"
mkdir -p data

# Build once, then run the binary (faster than `go run` under launchd).
go build -o data/jobscan . 2>>data/scan.log

OUT=$(./data/jobscan 2>>data/scan.log) || { echo "scan failed, see data/scan.log" >&2; exit 1; }

if [[ -z "${OUT// }" ]]; then
  echo "no new jobs"
  exit 0
fi

if [[ -x "$TG/venv/bin/python" ]]; then
  printf '%s' "$OUT" | "$TG/venv/bin/python" -I send.py && echo "sent $(grep -c '^[0-9]\+\. ' <<<"$OUT") jobs to Telegram"
else
  echo "$OUT"
  echo "(Telegram session not found at $TG — printed instead)" >&2
fi
