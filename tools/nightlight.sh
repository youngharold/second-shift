#!/bin/bash
# Start nightlight on the phone, from memory. nightlight.sh SERIAL [SECONDS]
# The phone must be in its fastboot menu. After SECONDS it goes back there.
here=$(dirname "$0"); P=${ANDROID_HOME:-$HOME/Library/Android/sdk}/platform-tools/fastboot
img=$(mktemp); trap 'rm -f "$img"' EXIT
z=$(date +%z)	# the phone has no idea of time zones, so it gets the local time
local=$(($(date +%s) + ${z:0:1}(10#${z:1:2} * 3600 + 10#${z:3:2} * 60) + 4))	# starting takes 4 seconds
"$here/edit-cmdline.py" "$here/../out/nightlight.img" "$img" "+now=$local" ${2:+"+run=$2"} >/dev/null || exit 1
"$P" -s "$1" boot "$img" 2>&1 | grep -E "Boot|FAIL|error"
