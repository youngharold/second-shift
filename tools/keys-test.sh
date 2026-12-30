#!/bin/sh
# What keys does with a computer that takes no key, one that is off, and one that stops half way.
#   docker run --rm -v "$PWD":/s:ro busybox sh /s/tools/keys-test.sh
# The USB port is pretended: it holds one report until the computer takes it, like the real one.
set -u
u=/t/sys/kernel/config/usb_gadget/plug; port=/t/sys/class/udc/usb
mkdir -p /t $u/functions/hid.0 $u/configs/c.1/hid.0 $port/device/gadget.0; cd /t
mknod /dev/hidg0 c 1 3; echo 1:0 >$u/functions/hid.0/dev; echo usb >$u/UDC; echo plug0 >/tmp/plug-on
echo configured >$port/state; echo 0 >$port/device/gadget.0/suspended
cat >/t/send <<'E'
send() {
    m=10; [ -z "${2:-}" ] || m=${2#0.}
    j=0; while [ -e /t/port ] && [ $j -lt $m ]; do usleep 100000; j=$((j + 1)); done
    [ ! -e /t/port ] || return 1
    echo "$1" >/t/port.new; mv /t/port.new /t/port
}
E
sed -e 's#/sys/#/t/sys/#g; s#^send() .*#. /t/send#' /s/initramfs/keys >/t/keys; grep -q '^\. /t/send' keys || { echo "WRONG: send is not where it was"; exit 1; }
chmod +x keys
(while :; do if [ -e /t/listens ] && [ -e /t/port ]; then cat port >>got; rm -f port; [ ! -e /t/slow ] || usleep 400000; [ ! -e /t/slower ] || usleep 800000; fi; usleep 20000; done) & computer=$!
trap 'kill $computer' EXIT
bad=0; ok() { if eval "$2"; then echo "right: $1"; else echo "WRONG: $1 (heard: $(cat /tmp/keys-heard 2>&1), got: $(tail -4 got | tr '\n' ' '))"; bad=1; fi; }
heard() { cut -d' ' -f$1 /tmp/keys-heard 2>/dev/null; }
fresh() { /t/keys stop >/dev/null; rm -f slow slower listens port got /tmp/keys-heard; : >got; }
last() { usleep 300000; tail -1 got; }

fresh; /t/keys start F12 9 >/dev/null; sleep 2
ok "it is found at once, so that the next one can take over" '[ -e /tmp/keys.pid ]'
ok "two seconds without an answer are two and not ten" '[ "$(heard 3)" = 0 ] && [ "$(heard 4)" -le 3 ]'
sleep 3; ok "nobody takes the key, and the seconds are counted" '[ "$(heard 3)" = 0 ] && [ "$(heard 4)" -ge 3 ]'

fresh; echo 1 >$port/device/gadget.0/suspended; /t/keys start F12 6 >/dev/null; sleep 5
ok "a computer that is off, but gives power, is not deaf" '[ "$(heard 4)" = 0 ] && [ ! -s got ]'
echo 0 >$port/device/gadget.0/suspended

fresh; : >listens; /t/keys start F12 20 >/dev/null; sleep 3
ok "it takes the key" '[ "$(heard 3)" -ge 2 ] && [ "$(heard 4)" -le 1 ]'
/t/keys press Down Enter >/dev/null; n=$(wc -l <got); f12=$(sed -n 2p got)
ok "whoever taps takes over, and nothing goes on beside it" '[ ! -e /tmp/keys.pid ] && sleep 2 && [ "$(wc -l <got)" = "$n" ]'
ok "every key is let go before the next one" '[ "$(tail -4 got | sed -n 2p)" = "\\000" ] && [ "$(last)" = "\\000" ]'

fresh; : >listens; /t/keys start F12 20 >/dev/null; sleep 2; rm listens; sleep 2 # it stops asking, with a key on its way
/t/keys stop >/dev/null; sleep 9; : >listens; sleep 2
ok "stopped half way, no key stays down, however late it asks again" '[ "$(last)" = "\\000" ]'
n=$(wc -l <got); sleep 2; ok "and then it is quiet" '[ "$(wc -l <got)" = "$n" ]'

fresh; : >listens; /t/keys start Esc 30 >/dev/null; sleep 8
ok "Esc comes four times, a fifth would close the menu" '[ "$(grep -vc "^.000$" got)" = 4 ]'
echo addressed >$port/state; sleep 1; echo configured >$port/state; sleep 5
ok "what was on is started anew: it comes again, but not for ever" '[ "$(grep -vc "^.000$" got)" = 7 ] && [ ! -e /tmp/keys.pid ]'

fresh; : >listens; /t/keys start Esc 30 >/dev/null; sleep 1; echo addressed >$port/state; sleep 1; echo configured >$port/state; sleep 7
ok "when it takes the phone anew, the keys before that do not count" '[ "$(heard 3)" -ge 2 ] && [ "$(grep -vc "^.000$" got)" -le 7 ]'

fresh; /t/keys start Esc 30 >/dev/null; i=0; while [ $i -lt 12 ]; do usleep 700000; rm -f port; i=$((i + 1)); done
ok "what a new start throws away was not heard" '[ "$(heard 3)" = 0 ] && [ "$(heard 4)" -ge 3 ] && [ -e /tmp/keys.pid ]'

fresh; : >slow; : >listens; /t/keys start Esc 30 >/dev/null; sleep 14
ok "one that looks only twice a second is heard, and gets Esc four times" '[ "$(heard 3)" = 4 ] && [ "$(grep -vc "^.000$" got)" = 4 ]'
fresh; : >slower; : >listens; /t/keys start Esc 30 >/dev/null; sleep 20
ok "one that is slower still does not get Esc for ever" '[ "$(grep -vc "^.000$" got)" -le 6 ]'

fresh; : >listens; echo addressed >$port/state; /t/keys start F12 3 >/dev/null; sleep 6
ok "somebody walks to the computer, and nothing is over by then" '[ -e /tmp/keys.pid ] && [ ! -s got ]'
echo configured >$port/state; sleep 5; n=$(grep -vc "^.000$" got); sleep 2
ok "when they are over, it says so" '[ "$(heard 5)" = 1 ]'
ok "the seconds count from when it hears us" '[ $n -ge 3 ] && [ "$(grep -vc "^.000$" got)" = $n ] && [ "$(last)" = "\\000" ]'
echo addressed >$port/state; sleep 1; echo configured >$port/state; sleep 2
ok "and they begin anew when it starts anew" '[ "$(grep -vc "^.000$" got)" -ge $((n + 2)) ]'
again() { echo addressed >$port/state; sleep 1; echo configured >$port/state; sleep 1; }
again; again; again; ok "the fifth time as well" '[ -e /tmp/keys.pid ]'; again
ok "one that comes and goes for ever is no start" 'sleep 1; [ ! -e /tmp/keys.pid ] && [ "$(last)" = "\\000" ]'

fresh; /t/keys start F12 4 >/dev/null; sleep 1 # it takes nothing and crashes with a key on its way. That is let go for ten seconds
echo addressed >$port/state; rm -f port; sleep 5; echo configured >$port/state; : >listens; : >got; sleep 8
ok "it crashes with a key on its way, and the key comes again" '[ "$(grep -vc "^.000$" got)" -ge 3 ]'

fresh; echo addressed >$port/state; WAIT=3 /t/keys start F12 3 >/dev/null; sleep 5
ok "nobody comes, and one day it ends" '[ ! -e /tmp/keys.pid ]'
/t/keys start F12 3 >/dev/null; sleep 5; ok "but not soon" '[ -e /tmp/keys.pid ]'
echo "" >$u/UDC; sleep 2; ok "the phone is no plug any more, and it ends at once" '[ ! -e /tmp/keys.pid ]'; echo usb >$u/UDC
[ $bad = 0 ] && echo "all rules work"; exit $bad
