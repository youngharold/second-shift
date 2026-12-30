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
    j=0; while [ -e /t/port ] && [ $j -lt 10 ]; do usleep 100000; j=$((j + 1)); done
    [ ! -e /t/port ] || return 1
    echo "$1" >/t/port.new; mv /t/port.new /t/port
}
E
sed -e 's#/sys/#/t/sys/#g; s#^send() .*#. /t/send#' /s/initramfs/keys >/t/keys; grep -q '^\. /t/send' keys || { echo "WRONG: send is not where it was"; exit 1; }
chmod +x keys
(while :; do if [ -e /t/listens ] && [ -e /t/port ]; then cat port >>got; rm -f port; fi; usleep 20000; done) & computer=$!
trap 'kill $computer' EXIT
bad=0; ok() { if eval "$2"; then echo "right: $1"; else echo "WRONG: $1 (heard: $(cat /tmp/keys-heard 2>&1), got: $(tail -4 got | tr '\n' ' '))"; bad=1; fi; }
heard() { cut -d' ' -f$1 /tmp/keys-heard 2>/dev/null; }
fresh() { /t/keys stop >/dev/null; rm -f listens port got /tmp/keys-heard; : >got; }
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
ok "Esc comes four times, a fifth would close the menu" '[ "$(grep -vc "^.000$" got)" = 4 ] && [ ! -e /tmp/keys.pid ]'

fresh; : >listens; /t/keys start Esc 30 >/dev/null; sleep 1; echo addressed >$port/state; sleep 1; echo configured >$port/state; sleep 7
ok "when it takes the phone anew, the keys before that do not count" '[ "$(heard 3)" -ge 2 ] && [ "$(grep -vc "^.000$" got)" -le 7 ]'
[ $bad = 0 ] && echo "all rules work"; exit $bad
