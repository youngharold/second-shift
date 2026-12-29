#!/bin/sh
# outside-key.sh   type or paste the key for a stronger model, over the USB cable
# It goes into /data/settings/outside.key on the phone. It is not shown, and
# nothing of it stays on this computer. start.json says for which model it is.
set -eu
here=$(dirname "$0"); sh() { "$here/phone-shell.py" "$@"; }
[ -t 0 ] || { echo "run this in a terminal, so that you can type the key"; exit 1; }
printf 'The key (nothing is shown while you type): '
trap 'stty echo; echo' EXIT INT TERM
stty -echo; IFS= read -r key; stty echo; echo
case $key in *[!!-~]*|'') echo "that cannot be a key"; exit 1;; esac
sh --wait 15 "storage && mkdir -p -m 700 /data/settings && echo storage-open" </dev/null | grep -qx storage-open || { echo "the phone has no storage for us"; exit 1; }
printf '%s\n' "$key" | sh --put /data/settings/outside.key
sh "chmod 600 /data/settings/outside.key; sync; [ -s /data/settings/outside.key ] && echo The phone has it now" </dev/null
