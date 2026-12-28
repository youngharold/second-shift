#!/bin/sh
# Test caretaker's battery rules with made-up readings. A second counts as a
# minute. Runs in the builder: guard-test.sh PATH_TO_CARETAKER
c=$1; w=$(mktemp -d); bad=0
try() { # try NAME WANTED TEMP CAPACITY CURRENT STAY(y/n) SECONDS
    d=$w/$1; mkdir -p "$d/b"
    [ "$3" = - ] || echo "$3" >"$d/b/temp"; [ "$4" = - ] || echo "$4" >"$d/b/capacity"; echo "$5" >"$d/b/current_now"
    [ "$6" = n ] || touch "$d/stay"
    timeout "$7" "$c" test "$d/b" "$d/stay" >"$d/out"; r=$?
    if [ $r = "$2" ]; then echo "right: $1 ($(tail -1 "$d/out" | cut -d: -f2-))"; else echo "WRONG: $1 gave $r, wanted $2"; echo x >>"$w/bad"; fi
}
# 10 back to Android, 11 switched off, 124 still running when the time was over
try normal          124 330 100 0       y 40 &
try no-stay          10 330 100 0       n 40 &
try warm            124 479 80  0       y 8 &
try hot              10 495 80  500000  y 8 &
try empty            11 300 3   -200000 y 8 &
try empty-charging  124 300 3   900000  y 8 &
try nearly-dead      11 300 1   900000  y 8 &
try cold            124 -50 80  0       y 40 &
try cold-and-empty   11 -50 2   -100000 y 8 &
try no-temperature   10 -   80  0       y 40 &
try no-capacity      10 330 -   0       y 40 &
try nonsense         10 9999 80 0       y 40 &
wait
[ ! -e "$w/bad" ] && echo "all rules work"
r=$?; rm -rf "$w"; exit $r
