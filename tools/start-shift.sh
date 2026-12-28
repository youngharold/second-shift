#!/bin/sh
# start-shift.sh WATCH.json [NOTIFY.url] <wifi.key
# Give the phone its settings over the USB cable and let it start work. The
# Wi-Fi key comes in on standard input (tools/wifi-key.py) and is not printed.
set -eu
here=$(dirname "$0")
"$here/phone-shell.py" --wait 15 --put /tmp/wifi.key
"$here/phone-shell.py" --put /tmp/watch.json <"$1"
[ $# -lt 2 ] || "$here/phone-shell.py" --put /tmp/notify.url <"$2"
"$here/phone-shell.py" --timeout 40 go-to-work
