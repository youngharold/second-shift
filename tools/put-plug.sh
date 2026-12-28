#!/bin/bash
# Put the drive that starts a computer (out/plug.img from BytesOS) on the phone.
#   tools/put-plug.sh PLUG.IMG
# It goes over the home network, because 40 MB would take long over the USB
# shell. Nothing else on the phone is changed.
set -euo pipefail
cd "$(dirname "$0")/.."
img=$1; [ "$(basename "$img")" = plug.img ] && [ -s "$img" ] || { echo "that is no plug.img: $img"; exit 1; }
tools/put-files.sh /data/plug "$img"
sum=$(shasum -a 256 "$img" | cut -c1-64)
python3 tools/phone-shell.py --wait 30 --timeout 60 "cd /data/plug && echo '$sum  plug.img' >plug.sha256; sync; plug check" </dev/null | grep "^plug: ready"
