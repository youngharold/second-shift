#!/bin/bash
# Put files on the phone over the home network, each checked by its sum.
#   tools/put-files.sh FOLDER_ON_THE_PHONE FILE...
set -euo pipefail
to=$1; shift
here=$(cd "$(dirname "$0")/.." && pwd)
sh() { python3 "$here/tools/phone-shell.py" --wait 30 --timeout "${T:-400}" "$@" </dev/null; }
w=$(mktemp -d); do=""
me=$(python3 -c 'import socket; s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.connect(("192.0.2.1",9)); print(s.getsockname()[0])')
for f; do
    [ -s "$f" ] || { echo "no such file: $f"; exit 1; }
    n=$(basename "$f"); [[ $n =~ ^[A-Za-z0-9._-]+$ ]] || { echo "please a simple name: $n"; exit 1; }
    ln -s "$(cd "$(dirname "$f")" && pwd)/$n" "$w/$n"
    s=$(shasum -a 256 "$f" | cut -c1-64)
    do="$do; is $n $s || { rm -f $n.new; wget -q -O $n.new http://$me:8099/$n && is $n.new $s && mv $n.new $n; }; is $n $s && echo \"$n is there\" || { echo \"$n is NOT there\"; bad=1; }"
done
(cd "$w" && exec python3 -m http.server 8099 --bind "$me" >/dev/null 2>&1) & web=$!
trap 'kill $web; wait $web 2>/dev/null || true; rm -rf "$w"' EXIT
sleep 1
sh "storage >/dev/null 2>&1 || echo 'no storage'; grep -q ' /data ' /proc/mounts && { is() { [ \"\$(sha256sum \$1 2>/dev/null | cut -c1-64)\" = \$2 ]; }; bad=; mkdir -p $to; cd $to$do; sync; [ -z \"\$bad\" ] && echo all-there; }" | tee /tmp/put-files.$$ | grep -E "^([^ ]+ is (NOT )?|all-)there$|^no storage$"
grep -q "^all-there" /tmp/put-files.$$ && rm /tmp/put-files.$$
