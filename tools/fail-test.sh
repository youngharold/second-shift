#!/bin/bash
# fail-test.sh SERIAL IMAGE   Does the phone come back to its fastboot menu by itself?
# Breaks things on purpose: the watchdog's food, and two starts with a wrong command line.
here=$(cd "$(dirname "$0")" && pwd); P=${ANDROID_HOME:-$HOME/Library/Android/sdk}/platform-tools/fastboot; bad=0
menu() { "$P" devices | grep -q "$1"; }
back() { # NAME SERIAL LIMIT
    s=$SECONDS
    while [ $((SECONDS - s)) -lt "$3" ]; do
        menu "$2" && { echo "$1: back in the menu after $((SECONDS - s)) s"; return; }
        sleep 1
    done
    echo "$1: NOT back after $3 s"; bad=1
}
broken() { # NAME SERIAL IMAGE OLD NEW
    f=$(mktemp)
    python3 - "$3" "$f" "$4" "$5" <<'PY'
import sys
d = bytearray(open(sys.argv[1], "rb").read())
c = d[64:576].split(b"\0")[0] + (d[608:1632].split(b"\0")[0] if d[575] else b"")
assert c.count(sys.argv[3].encode()) == 1
c = c.replace(sys.argv[3].encode(), sys.argv[4].encode())
assert len(c) < 512, len(c)
d[64:576] = c.ljust(512, b"\0"); d[608:1632] = bytes(1024)
open(sys.argv[2], "wb").write(d)
PY
    "$P" -s "$2" boot "$f" 2>&1 | grep -qE "Booting +OKAY" || { echo "$1: did not start"; bad=1; }
    rm -f "$f"; sleep 2
    back "$1" "$2" 60
}
case "${3:-all}" in *food*|all)
    menu "$1" && { "$here/phone-boot.sh" "$1" "$2" >/dev/null; sleep 3; }
    # It stands still while all cores rest, so one of them gets something to do
    "$here/phone-shell.py" --wait 10 "touch /tmp/stay /tmp/no-food2; (while :; do :; done) >/dev/null 2>&1 &" >/dev/null
    back "no food for the chip's watchdog, 30 s" "$1" 60
    menu "$1" && { "$here/phone-boot.sh" "$1" "$2" >/dev/null; sleep 3; }
    "$here/phone-shell.py" --wait 10 "touch /tmp/stay /tmp/no-food0" >/dev/null
    back "no food for the watchdog in the kernel, 90 s" "$1" 120 ;;
esac
case "${3:-all}" in *hang*|all)
    broken "hangs quietly in the start" "$1" "$2" "rdinit=/init" "rdinit=/bin/status-screen angler_safe_start.seconds=12"
    ;;
esac
case "${3:-all}" in *ends*|all)
    broken "first program ends" "$1" "$2" "rdinit=/init" "rdinit=/bin/go-to-work" ;;
esac
exit $bad
