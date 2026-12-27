#!/bin/sh
# CLI smoke test for recur. Usage: tools/smoke.sh [path/to/recur]
# Builds ./recur first when no binary is given.
set -eu

bin=${1:-}
if [ -z "$bin" ]; then
  go build -o recur ./cmd/recur
  bin=./recur
fi

fail() {
  echo "smoke: $*" >&2
  exit 1
}

"$bin" --help > /dev/null || fail "--help should exit 0"

got=$("$bin" --version)
[ "$got" = "recur 0.1.0" ] || fail "--version printed '$got'"

got=$("$bin" "FREQ=WEEKLY;INTERVAL=2;BYDAY=TU" --start 2026-01-06 --count 5 | tr '\n' ' ')
[ "$got" = "2026-01-06 2026-01-20 2026-02-03 2026-02-17 2026-03-03 " ] || fail "every second Tuesday printed '$got'"

got=$("$bin" "FREQ=MONTHLY;BYDAY=-1FR" --start 2026-01-01 --until 2026-12-31 --json)
want='{"rule":"FREQ=MONTHLY;BYDAY=-1FR","start":"2026-01-01","count":12,"occurrences":["2026-01-30","2026-02-27","2026-03-27","2026-04-24","2026-05-29","2026-06-26","2026-07-31","2026-08-28","2026-09-25","2026-10-30","2026-11-27","2026-12-25"]}'
[ "$got" = "$want" ] || fail "last Fridays as JSON printed '$got'"

got=$("$bin" "RRULE:FREQ=DAILY;BYHOUR=9,17;BYMINUTE=30" --start 2026-01-01T00:00:00 --count 3 | tr '\n' ' ')
[ "$got" = "2026-01-01T09:30:00 2026-01-01T17:30:00 2026-01-02T09:30:00 " ] || fail "BYHOUR and BYMINUTE printed '$got'"

status=0
err=$("$bin" "FREQ=WEEKLY;BYDAY=TU" --start 2026-01-06 2>&1 > /dev/null) || status=$?
[ "$status" -eq 2 ] || fail "a rule with no limit should exit 2, not $status"
want="recur: the rule has no COUNT or UNTIL, so give a maximum count or an end date
Try 'recur --help' for usage."
[ "$err" = "$want" ] || fail "a rule with no limit printed '$err'"

status=0
got=$("$bin" "FREQ=DAILY;BYEASTER=0" --start 2026-01-06 --count 2 --json) || status=$?
[ "$status" -eq 2 ] || fail "an unsupported part should exit 2, not $status"
[ "$got" = '{"error":{"kind":"unsupported","message":"BYEASTER is a non-standard extension and is not supported"}}' ] || fail "JSON error printed '$got'"

echo "smoke: ok"
