#!/bin/bash
# hang-test.sh SERIAL IMAGE MODE   Hang the phone while it falls asleep. It must
# come back to its fastboot menu by itself. Modes: see drivers/soc/qcom/hang-test.c
here=$(cd "$(dirname "$0")" && pwd); P=${ANDROID_HOME:-$HOME/Library/Android/sdk}/platform-tools/fastboot
"$here/start-test.sh" "$1" "$2" 1 | tail -1
"$here/phone-shell.py" "touch /tmp/stay; insmod /lib/hang-test.ko mode=$3 && (sleep 2; echo freeze >/sys/power/state) >/dev/null 2>&1 &" >/dev/null
s=$SECONDS
while [ $((SECONDS - s)) -lt 120 ]; do
    "$P" devices | grep -q "$1" && { echo "hang $3: back in the menu after $((SECONDS - s - 2)) s"; exit 0; }
    sleep 1
done
echo "hang $3: NOT back after 120 s"; exit 1
