#!/bin/sh
# patience-test.sh AT_HOME   a minute passes in a moment: does it start again when the work does not succeed?
# Runs in a throwaway container only: it uses /data and /tmp as they are.
[ $$ = 1 ] || { echo "only in a container of its own"; exit 1; }
mkdir -p /t /data /tmp/watch
for c in $(busybox --list); do ln -sf "$(command -v busybox)" "/t/$c" 2>/dev/null; done
rm -f /t/reboot /t/storage /t/devmem /t/to-menu /t/go-to-work /t/sleep
printf '#!/bin/sh\necho "RESTART" >>/tmp/out; kill $PPID\n' >/t/reboot
printf '#!/bin/sh\nexit 0\n' | tee /t/storage /t/go-to-work >/dev/null
printf '#!/bin/sh\necho "(crash starts it again)" >>/tmp/out\n' >/t/devmem
printf '#!/bin/sh\necho "MENU" >>/tmp/out; kill $PPID\n' >/t/to-menu
# Each "minute" may bring the note of the watcher: /tmp/plan holds a pattern, one letter per minute
printf '#!/bin/sh\n[ "$1" = 60 ] || exit 0\nn=$(cat /tmp/min 2>/dev/null || echo 0); n=$((n+1)); echo $n >/tmp/min\n[ $n -gt 900 ] && kill $PPID\n[ "$(cut -c$n /tmp/plan)" = o ] && touch /tmp/watch/online\nexit 0\n' >/t/sleep
chmod +x /t/*
sed 's#^export PATH=/bin#export PATH=/t#; s#/dev/kmsg#/tmp/kmsg#' "$1" >/tmp/at-home.t; chmod +x /tmp/at-home.t
touch /tmp/setup-done
run() { : >/tmp/out; : >/tmp/kmsg; rm -f /tmp/min /tmp/watch/*; [ -z "$2" ] || touch "$2"; echo "$1" >/tmp/plan; touch /tmp/watch/said-goodbye; home=1 sh /tmp/at-home.t 2>/dev/null; echo "$(cat /tmp/out) after $(cat /tmp/min) min, starts $(cat /data/starts), patience $(cat /data/patience 2>/dev/null)"; rm -f "$2"; }
echo "never online:        $(run x)"
echo "again:               $(run x)"
echo "again:               $(run x)"
echo "again:               $(run x)"
echo "again:               $(run x)"
echo "online once, then not: $(run xxxxxo)"
echo "online every minute: $(run "$(yes o | head -1200 | tr -d '\n')")"
echo "hands off:           $(run x /tmp/hands-off)"
echo 4 >/data/starts; echo "after 4 bad starts:  $(run x)"
echo 3 >/data/starts; echo "after 3, careful:    $(run x)$([ -e /tmp/careful ] && grep -c "careful for" /tmp/kmsg | sed 's/^/, it says so: /')"; rm -f /tmp/careful /tmp/at-work
echo 2 >/data/starts; echo "after 2 bad starts:  $(run "$(yes o | head -1200 | tr -d '\n')")"
mkdir /data/starts.new; echo 3 >/data/starts; echo "storage takes no writing: $(run x)"; rmdir /data/starts.new
printf '#!/bin/sh\nexec /bin/sleep 3 >/dev/null 2>&1\n' >/t/go-to-work; echo 0 >/data/starts; rm -f /data/patience; echo "going to work hangs:  $(run x)"
