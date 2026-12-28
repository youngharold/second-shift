#!/bin/sh
# settings.sh WATCH.json [NOTIFY.url|-] [START.json] <wifi.key
# Give an installed system its settings, over the USB cable. They stay on the
# phone's storage, so it finds them at every start. Whoever has the phone can
# read them: the key opens your Wi-Fi network, though it is not the password.
# The key comes in on standard input (tools/wifi-key.py) and is not printed.
set -eu
here=$(dirname "$0"); sh() { "$here/phone-shell.py" "$@"; }
sh --wait 15 "storage && mkdir -p -m 700 /data/settings && echo storage-open" | grep -qx storage-open || { echo "the phone has no storage for us"; exit 1; }
sh --put /data/settings/wifi.key
sh --put /data/settings/watch.json <"$1"
[ "${2:--}" = - ] || sh --put /data/settings/notify.url <"$2"
[ $# -lt 3 ] || sh --put /data/settings/start.json <"$3"
sh "chmod 600 /data/settings/*; sync; ls -l /data/settings"
