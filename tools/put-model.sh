#!/bin/bash
# Give the phone its own language model.
#   tools/put-model.sh LLAMA-SERVER MODEL.gguf
# LLAMA-SERVER is llama.cpp's server as one static arm64 program, see
# tools/build-llama.sh in the BytesOS repository.
set -euo pipefail
cd "$(dirname "$0")/.."
[ "$(basename "$1")" = llama-server ] && [[ "$2" = *.gguf ]] || { sed -n 2,5p "$0"; exit 1; }
tools/put-files.sh /data/model "$1" "$2"
sums=$( (cd "$(dirname "$1")" && shasum -a 256 llama-server) && (cd "$(dirname "$2")" && shasum -a 256 "$(basename "$2")") )
python3 tools/phone-shell.py --wait 30 --timeout 60 "cd /data/model && echo '$sums' >sums; for f in *.gguf; do grep -q \" \$f\\\$\" sums || rm -f \"\$f\"; done; rm -f /tmp/model/llama-server; sync; ls; echo model-is-there" </dev/null | grep "^model-is-there"
