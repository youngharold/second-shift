#!/bin/bash
# Start the image several times in a row and check the result each time.
# start-test.sh SERIAL IMAGE TIMES     The phone must run the test system or be
# in its fastboot menu. The phone goes back to the menu two
# minutes after the last command, so a kernel that loses its USB port does not
# strand it. "touch /tmp/stay" keeps it running.
here=$(dirname "$0"); P=${ANDROID_HOME:-$HOME/Library/Android/sdk}/platform-tools/fastboot; good=0
try=$(mktemp); trap 'rm -f "$try"' EXIT
"$here/edit-cmdline.py" "$2" "$try" +menu_after=120 >/dev/null || exit 1
for n in $(seq 1 "$3"); do
    if ! "$P" devices | grep -q "$1"; then
        "$here/phone-shell.py" "(sleep 1; to-menu) >/dev/null 2>&1 &" >/dev/null
        for i in $(seq 1 30); do "$P" devices | grep -q "$1" && break; sleep 1; done
    fi
    out=$("$here/phone-boot.sh" "$1" "$try") || { echo "start $n: $out"; exit 1; }
    sleep 2
    r=$("$here/phone-shell.py" --wait 10 "report")
    line=$(echo "$r" | grep -E "up |cores|sleep|heat" | tr -s ' ' | tr '\n' '|')
    echo "$r" | grep -q "cores online: 0-3 of 0-3" && echo "$r" | grep -q "sleep states: .*OFF" && { good=$((good + 1)); echo "start $n: ok | $line"; } || echo "start $n: NOT OK | $line"
done
echo "$good of $3 starts had all cores and their sleep states"
[ "$good" = "$3" ]
