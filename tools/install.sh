#!/bin/bash
# install.sh SERIAL IMAGE [erase-android-data]
# Put the system on the phone's own storage, so that it starts by itself.
#
# It replaces the "boot" area. Android does not start any more until its own
# boot.img is back: fastboot flash boot boot.img, from Google's original
# software for the phone. Nothing else is touched, above all not the start code,
# so the fastboot menu stays the way back.
#
# The first time, add "erase-android-data": that makes a small file system for
# settings and notes where Android had its data. THAT DATA IS GONE THEN. Later
# versions keep it.
#
# It starts the image from memory first, to show that it works on this phone.
set -eu
here=$(cd "$(dirname "$0")" && pwd); T=${ANDROID_HOME:-$HOME/Library/Android/sdk}/platform-tools; P=$T/fastboot
[ $# -ge 2 ] || { sed -n '2,17s/^# \{0,1\}//p' "$0"; exit 2; }
serial=$1; image=$2; erase=${3:-}
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
var() { "$P" -s "$serial" getvar "$1" 2>&1 | sed -n "s/^$1: *//p" | head -1 | tr -d '\r\t '; }

# What needs no phone first, so that a refused image changes nothing
[ -z "$erase" ] || [ "$erase" = erase-android-data ] || { echo "$erase?"; exit 2; }
"$here/edit-cmdline.py" "$image" "$w/boot.img" +home=1 >"$w/cmdline"
grep -q "menu_after=" "$w/cmdline" && { echo "this image is made for a test"; exit 1; }
size=$(wc -c <"$w/boot.img" | tr -d ' ')
# The start code does not tell the size of this area. On every Nexus 6P it is 32 MiB
[ "$size" -le 33554432 ] || { echo "the image does not fit"; exit 1; }

"$here/start-test.sh" "$serial" "$image" 1 || { echo "the image does not start from memory"; exit 1; }
# A new version begins with a clean count of bad starts. Tests that somebody ended
# by hand look the same as crashes, and three of them end in the fastboot menu
"$here/phone-shell.py" "storage >/dev/null 2>&1 && rm -f /data/starts && sync; (sleep 1; to-menu) >/dev/null 2>&1 &" >/dev/null
for i in $(seq 1 40); do "$P" devices | grep -q "$serial" && break; sleep 1; done
"$P" devices | grep -q "$serial" || { echo "the phone is not in its fastboot menu"; exit 1; }
[ "$(var product)" = angler ] || { echo "this is not a Nexus 6P"; exit 1; }
[ "$(var unlocked)" = yes ] || { echo "the phone is locked"; exit 1; }

if [ "$erase" = erase-android-data ]; then
    # 4 GB of the area are plenty. "sparse" sends only what is not empty
    "$T/mke2fs" -q -t ext4 -b 4096 -m 1 -L second-shift -E android_sparse "$w/data.img" 4G
    "$P" -s "$serial" flash userdata "$w/data.img"
fi
"$P" -s "$serial" flash boot "$w/boot.img"
"$P" -s "$serial" reboot
for i in $(seq 1 60); do ls /dev/cu.usbmodem*test*kernel* >/dev/null 2>&1 && break; sleep 1; done
sleep 4
want=$(shasum -a 256 <"$w/boot.img" | cut -c1-64)
check='d=$(grep -lx PARTNAME=boot /sys/class/block/*/uevent); d=${d%/uevent}; head -c '$size' /dev/${d##*/} | sha256sum | cut -c1-64; tr " " "\n" </proc/cmdline | grep home=; ls -d /tmp/at-home; dmesg | grep "second-shift: .*storage" | tail -2'
"$here/phone-shell.py" --wait 20 --timeout 30 "$check" | tee "$w/out"
grep -q "$want" "$w/out" && grep -qx "home=1" "$w/out" && grep -qx "/tmp/at-home" "$w/out" || { echo "NOT right: the phone does not run from its own storage"; exit 1; }
echo "installed: what is on the phone is what was sent, and it runs"
