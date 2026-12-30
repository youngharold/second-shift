#!/bin/bash
# Let the phone's own language model go along when it puts BytesOS on a computer.
#   tools/put-mind.sh LLAMA-PC-V2 LLAMA-PC-V3
# These are llama.cpp's server for ordinary processors, see tools/build-llama-pc.sh in
# the BytesOS repository. The model must be there already, see put-model.sh.
set -euo pipefail
cd "$(dirname "$0")/.."
[ $# = 2 ] && [ "$(basename "$1")" = llama-pc-v2 ] && [ "$(basename "$2")" = llama-pc-v3 ] || { sed -n 2,5p "$0"; exit 1; }
tools/put-files.sh /data/model "$1" "$2"
sums=$( (cd "$(dirname "$1")" && shasum -a 256 llama-pc-v2) && (cd "$(dirname "$2")" && shasum -a 256 llama-pc-v3) )
python3 tools/phone-shell.py --wait 30 --timeout 60 "cd /data/model && grep -q '[.]gguf\$' sums && { grep -v ' llama-pc-' sums; echo '$sums'; } >sums.new && mv sums.new sums && sync && cat sums && echo mind-is-there" </dev/null | grep "^mind-is-there"
