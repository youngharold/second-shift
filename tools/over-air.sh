#!/bin/bash
# Give the phone a new start screen over the home network, without a cable.
#   tools/over-air.sh START ADDRESS [KEY]
# START is out/start of BytesOS, from its tools/build-start.sh. ADDRESS is where the phone is at
# home. KEY is the name of the phone, needed only once: it stands in /data/settings/door.name there.
# The phone must allow it, see "Without a cable" in docs/install.md.
#
# This builds nothing. It sends the program, asks the phone to use it, and waits until the phone
# says that it runs well, which takes at least five minutes. Meanwhile nobody should need the phone.
# Ends with 0 when it stays, 1 when the phone does not want it or has gone back, and 2 when that is
# not known after LONG seconds (2400).
set -euo pipefail
[ $# = 2 ] || [ $# = 3 ] || { sed -n '2,13s/^# \{0,1\}//p' "$0"; exit 1; }
file=$1; at=$2; key=${3:-}
reach=${REACH:-$(cd "$(dirname "$0")/../.." && pwd)/bytesos/out/reach}
[ -x "$reach" ] || { echo "there is no $reach. Build it with tools/build-plug.sh in BytesOS, or say REACH=..."; exit 1; }
[ "$(basename "$file")" = start ] || { echo "that is no start screen, its name would be start: $file"; exit 1; }
new=$("$reach" phone built "$file")
phone() { "$reach" -at "$at" ${key:+-phone "$key"} ${HOME_KEY:+-key "$HOME_KEY"} phone "$@"; }
# One word about how it is, and then why
how() {
    phone state 2>/dev/null | python3 -c '
import json, sys
new = int(sys.argv[1])
try: s = json.load(sys.stdin)
except ValueError: print("silent it does not answer"); sys.exit()
if s["built"] == new and s["from_home"]: print("good" if s["confirmed"] else "trial it runs, and has to prove itself for five minutes")
elif s["new"] == new and s["new_aside"]: print("aside")
elif s["new"] == new and s["new_failed"]: print("failed", *["\n    " + l for l in (s["log"] or [])[-12:]])
elif s["wanted"]: print("waits", s["needed"] or "it is about to begin")
else: print("other it runs another one")' "$new" || true
}

phone state >/dev/null # says why when that does not work
now=$(how)
case $now in good*|trial*) ;; *) phone give "$file"; phone use ;; esac
before=""; odd=0; end=$((SECONDS + ${LONG:-2400}))
while [ $SECONDS -lt $end ]; do
    now=$(how)
    [ "$now" = "$before" ] || case $now in trial*|waits*|silent*) echo "the phone: ${now#* }" ;; esac
    before=$now
    case $now in
    good*) echo "it runs well, and stays"; exit 0 ;;
    aside*) echo "the phone has put it aside and runs its built-in one. Start this again to give it once more"; exit 1 ;;
    failed*) echo "it did not work, and the phone has gone back to its built-in one. Its log ends with:${now#failed}"; exit 1 ;;
    other*) odd=$((odd + 1)); [ $odd -lt 5 ] || { echo "the phone runs another one, and does not try this one. See its log: reach phone state"; exit 1; } ;;
    *) odd=0 ;;
    esac
    sleep "${EVERY:-10}"
done
echo "I do not know how it ended: ${before#* }"
exit 2
