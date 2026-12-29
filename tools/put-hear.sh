#!/bin/bash
# Let the phone understand speech, by itself.
#   tools/put-hear.sh FOLDER
# FOLDER is out/voice of the BytesOS repository, made by voice/build.sh there.
set -euo pipefail
cd "$(dirname "$0")/.."
f=${1:-}; [ -x "$f/hear" ] && [ -s "$f/model/encoder.ort" ] || { sed -n 2,4p "$0"; exit 1; }
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
cp "$f/hear" "$f"/model/* "$w/"; (cd "$w" && shasum -a 256 -- * >"$w/../sums.$$"); mv "$w/../sums.$$" "$w/sums"
tools/put-files.sh /data/hear "$w"/*
python3 tools/phone-shell.py --wait 30 --timeout 30 "rm -f /tmp/hear/hear; sync; echo it-can-hear" </dev/null | grep "^it-can-hear"
