#!/bin/bash
# work-test.sh   Break the parts of the phone's work one after another and see
# whether each is repaired by itself. The phone must be at work.
here=$(cd "$(dirname "$0")" && pwd); sh() { "$here/phone-shell.py" --wait 10 --timeout 20 "$@" | grep -v '^\$ '; }
pid() { sh 'pidof watcher' | tr -dc '0-9'; }
bad=0; say() { echo "$1"; case "$1" in NOT*) bad=1 ;; esac; }
wait_new() { # NAME OLD LIMIT
    s=$SECONDS
    while [ $((SECONDS - s)) -lt "$3" ]; do
        n=$(pid); [ -n "$n" ] && [ "$n" != "$2" ] && { say "repaired: $1, after $((SECONDS - s)) s"; return; }
        sleep 1
    done
    say "NOT repaired: $1"
}
old=$(pid); [ -n "$old" ] || { echo "the watcher is not running"; exit 1; }
sh "kill -9 $old"; wait_new "watcher killed" "$old" 20
sh 'touch /tmp/watch/no-data' >/dev/null
s=$SECONDS; until sh 'tail -3 /tmp/wifi.log' | grep -q 'no data comes through' && [ "$(sh 'ip -4 -o addr show wlan0' | grep -c inet)" = 1 ]; do
    [ $((SECONDS - s)) -gt 60 ] && break; sleep 2; done
[ $((SECONDS - s)) -le 60 ] && say "repaired: link without data, after $((SECONDS - s)) s" || say "NOT repaired: link without data"
sh 'touch /tmp/watch/leaving' >/dev/null; sleep 5
[ "$(sh 'ls /tmp/watch' | grep -c said-goodbye)" = 1 ] && say "right: a last message before leaving" || say "NOT right: no last message"
sh 'rm -f /tmp/watch/leaving /tmp/watch/said-goodbye' >/dev/null
old=$(pid); sh "kill -STOP $old; touch -d '2026-01-01 00:00' /tmp/watch/alive" >/dev/null
wait_new "watcher frozen" "$old" 130
exit $bad
